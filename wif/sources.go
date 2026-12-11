package wif

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	maxSourceTokenBytes  = 16 * 1024
	maxSourceAnswerBytes = 64 * 1024
	sourceRequestTimeout = 5 * time.Second

	// SourceFetchTimeout is how long a TokenSourceFunc or custom TokenSource may take before the attempt counts
	// as failed.
	SourceFetchTimeout = 10 * time.Second

	gceMetadataHostEnv     = "GCE_METADATA_HOST"
	gceMetadataDefaultHost = "metadata.google.internal"
	azureIMDSEnv           = "AZURE_POD_IDENTITY_AUTHORITY_HOST"
	azureIMDSDefault       = "http://169.254.169.254"
	// azureAppIdentityEnv is set by Azure App Service, Functions and Container Apps, whose managed identity
	// endpoint is not VM IMDS.
	azureAppIdentityEnv = "IDENTITY_ENDPOINT"
)

// fetchTimeout is SourceFetchTimeout; tests shorten it.
var fetchTimeout = SourceFetchTimeout

// hostAndPort is a host name or IP address, IPv6 in brackets, with an optional port.
var hostAndPort = regexp.MustCompile(`^(?:[A-Za-z0-9.-]+|\[[0-9A-Fa-f:.]+\])(?::[0-9]{1,5})?$`)

// TokenSource produces one source ID token per call.
//
// A custom source gets SourceFetchTimeout per call: its context is cancelled then, and the attempt counts as
// failed even if the call has not returned.
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}

// TokenSourceFunc adapts a function to a TokenSource, for platforms the built-in sources do not cover.
type TokenSourceFunc func(ctx context.Context) (string, error)

func (f TokenSourceFunc) Token(ctx context.Context) (string, error) {
	return f(ctx)
}

// builtInSource is a source whose requests carry their own timeouts, so it runs without the SourceFetchTimeout
// cap: AWS chains up to four requests, which a single cap could cut off while still healthy.
type builtInSource interface {
	TokenSource
	describe() string
}

func describeSource(source TokenSource) string {
	if s, ok := source.(builtInSource); ok {
		return s.describe()
	}
	if _, ok := source.(TokenSourceFunc); ok {
		return "callback source"
	}
	return "custom source"
}

// fetchSourceToken returns one checked source token, or an *Error.
func fetchSourceToken(ctx context.Context, source TokenSource) (string, error) {
	where := describeSource(source)
	var token string
	var err error
	if _, ok := source.(builtInSource); ok {
		token, err = source.Token(ctx)
	} else {
		token, err = fetchWithin(ctx, source, where, fetchTimeout)
	}
	if err != nil {
		var wifErr *Error
		if errors.As(err, &wifErr) {
			return "", wifErr
		}
		return "", sourceUnavailable(where + " returned an error")
	}
	return checkJWS(where, token)
}

// fetchWithin calls the source on its own goroutine and stops waiting for it after timeout.
func fetchWithin(ctx context.Context, source TokenSource, where string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	type outcome struct {
		token string
		err   error
	}
	done := make(chan outcome, 1)
	go func() {
		defer func() {
			if recover() != nil {
				done <- outcome{err: sourceUnavailable(where + " panicked")}
			}
		}()
		token, err := source.Token(ctx)
		done <- outcome{token, err}
	}()
	select {
	case o := <-done:
		return o.token, o.err
	case <-ctx.Done():
		return "", sourceUnavailable(fmt.Sprintf("%s did not answer within %g s", where, timeout.Seconds()))
	}
}

func checkJWS(where, value string) (string, error) {
	token := strings.TrimSpace(value)
	if len(token) > maxSourceTokenBytes {
		return "", sourceUnavailable(where + " returned a token over 16 KB")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", sourceUnavailable(where + " did not return a single JWS")
	}
	for _, part := range parts {
		if !isBase64URL(part) {
			return "", sourceUnavailable(where + " did not return a single JWS")
		}
	}
	return token, nil
}

func isBase64URL(part string) bool {
	if part == "" {
		return false
	}
	for _, c := range part {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	_, err := base64.RawURLEncoding.DecodeString(part)
	return err == nil
}

// Neither source client follows redirects: a source answer is the endpoint's own or nothing.
var (
	// internetHTTP reaches GitHub and STS, which may sit behind the HTTP_PROXY a locked-down network needs.
	internetHTTP = sourceClient(http.ProxyFromEnvironment)
	// metadataHTTP reaches link-local metadata and container credential endpoints, which a proxy cannot reach:
	// one in the same cloud would answer with its own instance's identity.
	metadataHTTP = sourceClient(nil)
)

func sourceClient(proxy func(*http.Request) (*url.URL, error)) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = proxy
	return &http.Client{
		Transport:     transport,
		Timeout:       sourceRequestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// requestFailed names the kind of failure only: transport errors carry URLs, which must not reach messages.
func requestFailed(where string, err error) *Error {
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return sourceUnavailable(where + ": timed out")
	}
	return sourceUnavailable(where + ": request failed")
}

func sourceGet(ctx context.Context, client *http.Client, rawURL string, header http.Header, where string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, sourceMisconfigured(where + ": invalid request URL")
	}
	request.Header = header
	return sourceDo(client, request, where, where)
}

// sourceDo sends a source request and returns the body of a 200; what names the endpoint in errors.
func sourceDo(client *http.Client, request *http.Request, where, what string) ([]byte, error) {
	response, err := client.Do(request)
	if err != nil {
		return nil, requestFailed(where, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, sourceUnavailable(fmt.Sprintf("%s answered HTTP %d", what, response.StatusCode))
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxSourceAnswerBytes))
	if err != nil {
		return nil, requestFailed(where, err)
	}
	return body, nil
}

func jsonString(body []byte, field string) (string, bool) {
	var object map[string]any
	if json.Unmarshal(body, &object) != nil {
		return "", false
	}
	value, ok := object[field].(string)
	return value, ok
}

// FileSource reads the source token from a file on every exchange, such as a projected Kubernetes token.
type FileSource struct {
	Path string
	// Format is "text" (the default) or "json".
	Format string
	// JSONField names the field holding the token when Format is "json".
	JSONField string
}

func (s *FileSource) describe() string {
	return "file source " + s.Path
}

func (s *FileSource) Token(context.Context) (string, error) {
	switch s.Format {
	case "", "text", "json":
	default:
		return "", configInvalid("token_source.format must be text or json")
	}
	if s.Format == "json" && s.JSONField == "" {
		return "", configInvalid("token_source.json_field is required")
	}
	info, err := os.Stat(s.Path)
	if err != nil {
		return "", sourceUnavailable(s.describe() + ": " + osReason(err))
	}
	if !info.Mode().IsRegular() {
		return "", sourceUnavailable(s.describe() + " is not a regular file")
	}
	file, err := os.Open(s.Path)
	if err != nil {
		return "", sourceUnavailable(s.describe() + ": " + osReason(err))
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxSourceTokenBytes+1))
	if err != nil {
		return "", sourceUnavailable(s.describe() + ": " + osReason(err))
	}
	if len(data) > maxSourceTokenBytes {
		return "", sourceUnavailable(s.describe() + " is over 16 KB")
	}
	if s.Format == "json" {
		value, ok := jsonString(data, s.JSONField)
		if !ok {
			return "", sourceUnavailable(s.describe() + " has no string field " + s.JSONField)
		}
		return value, nil
	}
	return string(data), nil
}

// EnvSource reads the source token from an environment variable on every exchange.
type EnvSource struct {
	Name string
}

func (s *EnvSource) describe() string {
	return "env source " + s.Name
}

func (s *EnvSource) Token(context.Context) (string, error) {
	value := os.Getenv(s.Name)
	if value == "" {
		return "", sourceMisconfigured(s.Name + " is unset or empty")
	}
	return value, nil
}

// GitHubActionsSource requests a GitHub Actions OIDC token; the job needs the id-token: write permission.
type GitHubActionsSource struct {
	// Audience defaults to the pool.
	Audience string
}

func (s *GitHubActionsSource) describe() string {
	return "github_actions source"
}

func (s *GitHubActionsSource) Token(ctx context.Context) (string, error) {
	const urlEnv, tokenEnv = "ACTIONS_ID_TOKEN_REQUEST_URL", "ACTIONS_ID_TOKEN_REQUEST_TOKEN"
	requestURL, requestToken := os.Getenv(urlEnv), os.Getenv(tokenEnv)
	var missing []string
	if requestURL == "" {
		missing = append(missing, urlEnv)
	}
	if requestToken == "" {
		missing = append(missing, tokenEnv)
	}
	if len(missing) > 0 {
		return "", sourceMisconfigured(strings.Join(missing, " and ") + " not set")
	}
	// The request token is a bearer credential: never sent over plain http off loopback.
	if requireHTTPSOrLoopback(requestURL, urlEnv) != nil {
		return "", sourceMisconfigured(urlEnv + " must be https (plain http only on loopback)")
	}
	u, err := url.Parse(requestURL)
	if err != nil {
		return "", sourceMisconfigured(urlEnv + " must be https (plain http only on loopback)")
	}
	query := u.Query()
	query.Set("audience", s.Audience)
	u.RawQuery = query.Encode()
	body, err := sourceGet(ctx, internetHTTP, u.String(), http.Header{"Authorization": {"Bearer " + requestToken}}, s.describe())
	if err != nil {
		return "", err
	}
	value, ok := jsonString(body, "value")
	if !ok {
		return "", sourceUnavailable(s.describe() + " response has no value")
	}
	return value, nil
}

// GCPSource requests an ID token for the attached service account from the GCE metadata server.
type GCPSource struct {
	// Audience defaults to the pool.
	Audience string
}

func (s *GCPSource) describe() string {
	return "gcp source"
}

func (s *GCPSource) Token(ctx context.Context) (string, error) {
	host := os.Getenv(gceMetadataHostEnv)
	if host == "" {
		host = gceMetadataDefaultHost
	}
	// A value with a path, user info or other URL parts would move the request elsewhere.
	if !hostAndPort.MatchString(host) {
		return "", sourceMisconfigured(gceMetadataHostEnv + " is not a host")
	}
	query := url.Values{"audience": {s.Audience}, "format": {"full"}}
	rawURL := "http://" + host + "/computeMetadata/v1/instance/service-accounts/default/identity?" + query.Encode()
	body, err := sourceGet(ctx, metadataHTTP, rawURL, http.Header{"Metadata-Flavor": {"Google"}}, s.describe())
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// AzureSource requests a managed identity token from Azure VM IMDS (VMs and scale sets).
type AzureSource struct {
	// Audience defaults to the pool.
	Audience string
	// ClientID selects a user-assigned identity.
	ClientID string
}

func (s *AzureSource) describe() string {
	return "azure source"
}

func (s *AzureSource) Token(ctx context.Context) (string, error) {
	override := os.Getenv(azureIMDSEnv)
	// App Service, Functions and Container Apps have no VM IMDS: without this, the fetch would time out.
	if override == "" && os.Getenv(azureAppIdentityEnv) != "" {
		return "", sourceMisconfigured(azureAppIdentityEnv + " is set: App Service, Functions and Container Apps" +
			" are not supported by the azure source; use a callback source")
	}
	base := override
	if base == "" {
		base = azureIMDSDefault
	}
	u, err := url.Parse(strings.TrimRight(base, "/") + "/metadata/identity/oauth2/token")
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", sourceMisconfigured(azureIMDSEnv + " is not a URL")
	}
	query := url.Values{"api-version": {"2018-02-01"}, "resource": {s.Audience}}
	if s.ClientID != "" {
		query.Set("client_id", s.ClientID)
	}
	u.RawQuery = query.Encode()
	body, err := sourceGet(ctx, metadataHTTP, u.String(), http.Header{"Metadata": {"true"}}, s.describe())
	if err != nil {
		return "", err
	}
	value, ok := jsonString(body, "access_token")
	if !ok {
		return "", sourceUnavailable(s.describe() + " response has no access_token")
	}
	return value, nil
}
