package wif

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

const (
	awsIMDSDefault       = "http://169.254.169.254/"
	ecsRelativeHost      = "http://169.254.170.2"
	stsDurationSeconds   = "300"
	awsContainerTokenEnv = "AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE"
)

// containerHosts are the ECS and EKS Pod Identity agent addresses, as url.URL.Hostname gives them.
var containerHosts = map[string]bool{"169.254.170.2": true, "169.254.170.23": true, "fd00:ec2::23": true}

// AWSSource requests a web identity token from STS GetWebIdentityToken, signed with the workload's AWS
// credentials (env keys, ECS or EKS Pod Identity container credentials, or EC2 instance metadata).
type AWSSource struct {
	// Audience defaults to the pool.
	Audience string
}

type awsCredentials struct {
	AccessKeyID     string `json:"AccessKeyId"`
	SecretAccessKey string `json:"SecretAccessKey"`
	SessionToken    string `json:"Token"`
}

func (s *AWSSource) describe() string {
	return "aws source"
}

func (s *AWSSource) Token(ctx context.Context) (string, error) {
	if err := rejectIRSA(); err != nil {
		return "", err
	}
	imds := &awsIMDS{ctx: ctx, base: strings.TrimRight(envOr("AWS_EC2_METADATA_SERVICE_ENDPOINT", awsIMDSDefault), "/") + "/latest/"}
	region := envOr("AWS_REGION", os.Getenv("AWS_DEFAULT_REGION"))
	if region == "" {
		var err error
		if region, err = imds.get("meta-data/placement/region"); err != nil {
			return "", err
		}
	}
	credentials, err := awsResolveCredentials(ctx, imds)
	if err != nil {
		return "", err
	}
	endpoint := envOr("AWS_ENDPOINT_URL_STS", "https://sts."+region+".amazonaws.com")
	if requireHTTPSOrLoopback(endpoint, "AWS_ENDPOINT_URL_STS") != nil {
		return "", sourceMisconfigured("AWS_ENDPOINT_URL_STS must be https (plain http only on loopback)")
	}
	endpointURL, err := url.Parse(endpoint)
	if err != nil {
		return "", sourceMisconfigured("AWS_ENDPOINT_URL_STS must be https (plain http only on loopback)")
	}
	// signSigV4 signs an empty query, so a query here would only produce a signature STS rejects.
	if endpointURL.RawQuery != "" || endpointURL.ForceQuery {
		return "", sourceMisconfigured("AWS_ENDPOINT_URL_STS must not have a query")
	}
	body := []byte(url.Values{
		"Action":            {"GetWebIdentityToken"},
		"Version":           {"2011-06-15"},
		"Audience.member.1": {s.Audience},
		"SigningAlgorithm":  {"RS256"},
		"DurationSeconds":   {stsDurationSeconds},
	}.Encode())
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointURL.String(), bytes.NewReader(body))
	if err != nil {
		return "", sourceMisconfigured("AWS_ENDPOINT_URL_STS must be https (plain http only on loopback)")
	}
	signSigV4(request, endpointURL, body, credentials, region, time.Now())
	answer, err := sourceDo(internetHTTP, request, s.describe(), "STS")
	if err != nil {
		return "", err
	}
	return stsWebIdentityToken(answer)
}

func stsWebIdentityToken(answer []byte) (string, error) {
	decoder := xml.NewDecoder(bytes.NewReader(answer))
	parsed := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			if !parsed {
				return "", sourceUnavailable("STS response is not XML")
			}
			break
		}
		parsed = true
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "WebIdentityToken" {
			continue
		}
		var value string
		if decoder.DecodeElement(&value, &start) == nil && value != "" {
			return value, nil
		}
	}
	if !parsed {
		return "", sourceUnavailable("STS response is not XML")
	}
	return "", sourceUnavailable("STS response has no WebIdentityToken")
}

// awsIMDS is EC2 instance metadata, IMDSv2 only; the session token is fetched on first use.
type awsIMDS struct {
	ctx   context.Context
	base  string
	token string
}

func (m *awsIMDS) get(path string) (string, error) {
	if m.token == "" {
		request, err := http.NewRequestWithContext(m.ctx, http.MethodPut, m.base+"api/token", nil)
		if err != nil {
			return "", sourceMisconfigured("AWS_EC2_METADATA_SERVICE_ENDPOINT is not a URL")
		}
		request.Header.Set("X-aws-ec2-metadata-token-ttl-seconds", "300")
		body, err := sourceDo(metadataHTTP, request, "aws source", "IMDS session token request")
		if err != nil {
			return "", err
		}
		m.token = string(body)
	}
	request, err := http.NewRequestWithContext(m.ctx, http.MethodGet, m.base+path, nil)
	if err != nil {
		return "", sourceMisconfigured("AWS_EC2_METADATA_SERVICE_ENDPOINT is not a URL")
	}
	request.Header.Set("X-aws-ec2-metadata-token", m.token)
	body, err := sourceDo(metadataHTTP, request, "aws source", "IMDS "+path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(body)), nil
}

func awsResolveCredentials(ctx context.Context, imds *awsIMDS) (awsCredentials, error) {
	keyID, secret := os.Getenv("AWS_ACCESS_KEY_ID"), os.Getenv("AWS_SECRET_ACCESS_KEY")
	if keyID != "" && secret != "" {
		return awsCredentials{AccessKeyID: keyID, SecretAccessKey: secret, SessionToken: os.Getenv("AWS_SESSION_TOKEN")}, nil
	}

	fullURI, relativeURI := os.Getenv("AWS_CONTAINER_CREDENTIALS_FULL_URI"), os.Getenv("AWS_CONTAINER_CREDENTIALS_RELATIVE_URI")
	if fullURI != "" || relativeURI != "" {
		target := fullURI
		if fullURI != "" {
			if err := requireContainerURI(fullURI); err != nil {
				return awsCredentials{}, err
			}
		} else {
			var err error
			if target, err = containerRelativeURL(relativeURI); err != nil {
				return awsCredentials{}, err
			}
		}
		authorization, err := containerAuthorization()
		if err != nil {
			return awsCredentials{}, err
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return awsCredentials{}, sourceMisconfigured("AWS container credentials URI is not a URL")
		}
		if authorization != "" {
			request.Header.Set("Authorization", authorization)
		}
		body, err := sourceDo(metadataHTTP, request, "aws source", "ECS credentials endpoint")
		if err != nil {
			return awsCredentials{}, err
		}
		return parseAWSCredentials(body, "ECS credentials")
	}

	roles, err := imds.get("meta-data/iam/security-credentials/")
	if err != nil {
		return awsCredentials{}, err
	}
	role, _, _ := strings.Cut(roles, "\n")
	role = strings.TrimSpace(role)
	if role == "" {
		return awsCredentials{}, sourceUnavailable("IMDS lists no instance role")
	}
	body, err := imds.get("meta-data/iam/security-credentials/" + role)
	if err != nil {
		return awsCredentials{}, err
	}
	return parseAWSCredentials([]byte(body), "IMDS credentials")
}

// rejectIRSA fails on an IRSA pod with no other credentials: IMDS would sign as the node role, which every pod on
// the node shares, so fail instead of quietly using a different identity.
func rejectIRSA() error {
	hasOther := (os.Getenv("AWS_ACCESS_KEY_ID") != "" && os.Getenv("AWS_SECRET_ACCESS_KEY") != "") ||
		os.Getenv("AWS_CONTAINER_CREDENTIALS_FULL_URI") != "" ||
		os.Getenv("AWS_CONTAINER_CREDENTIALS_RELATIVE_URI") != ""
	if os.Getenv("AWS_WEB_IDENTITY_TOKEN_FILE") != "" && !hasOther {
		return sourceMisconfigured("AWS_WEB_IDENTITY_TOKEN_FILE is set: IRSA is not supported by the aws source;" +
			" use a file source on that token file")
	}
	return nil
}

// requireContainerURI is the AWS SDKs' rule for a full container credentials URI: https, or http to loopback or to
// the ECS and EKS Pod Identity agent addresses, so the authorization token never crosses a network in clear.
func requireContainerURI(uri string) error {
	u, err := url.Parse(uri)
	ok := err == nil && u.Host != "" &&
		(u.Scheme == "https" || (u.Scheme == "http" && (isLoopback(u.Hostname()) || containerHosts[u.Hostname()])))
	if !ok {
		return sourceMisconfigured("AWS_CONTAINER_CREDENTIALS_FULL_URI must be https, loopback, or an ECS or EKS container address")
	}
	return nil
}

// containerRelativeURL is the ECS agent URL for a relative URI, which must be a path: anything else could move the host.
func containerRelativeURL(relative string) (string, error) {
	fail := sourceMisconfigured("AWS_CONTAINER_CREDENTIALS_RELATIVE_URI must be a path starting with /")
	if !strings.HasPrefix(relative, "/") {
		return "", fail
	}
	u, err := url.Parse(ecsRelativeHost + relative)
	if err != nil || u.Host != "169.254.170.2" || u.User != nil {
		return "", fail
	}
	return u.String(), nil
}

// containerAuthorization reads AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE (EKS Pod Identity) first, as the AWS SDKs do.
func containerAuthorization() (string, error) {
	path := os.Getenv(awsContainerTokenEnv)
	if path == "" {
		return os.Getenv("AWS_CONTAINER_AUTHORIZATION_TOKEN"), nil
	}
	file, err := os.Open(path)
	if err != nil {
		return "", sourceUnavailable(awsContainerTokenEnv + " " + path + ": " + osReason(err))
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxSourceTokenBytes+1))
	if err != nil {
		return "", sourceUnavailable(awsContainerTokenEnv + " " + path + ": " + osReason(err))
	}
	if len(data) > maxSourceTokenBytes {
		return "", sourceUnavailable(awsContainerTokenEnv + " is over 16 KB")
	}
	token := strings.TrimSpace(string(data))
	if token == "" {
		return "", sourceUnavailable(awsContainerTokenEnv + " is empty")
	}
	return token, nil
}

func parseAWSCredentials(body []byte, where string) (awsCredentials, error) {
	var credentials awsCredentials
	if json.Unmarshal(body, &credentials) != nil || credentials.AccessKeyID == "" || credentials.SecretAccessKey == "" {
		return awsCredentials{}, sourceUnavailable(where + " response is malformed")
	}
	return credentials, nil
}

// signSigV4 signs an STS POST. It uses wall-clock time, never the WIF test clock.
func signSigV4(request *http.Request, endpoint *url.URL, body []byte, credentials awsCredentials, region string, at time.Time) {
	amzDate := at.UTC().Format("20060102T150405Z")
	date := amzDate[:8]
	headers := map[string]string{
		"content-type": "application/x-www-form-urlencoded; charset=utf-8",
		"host":         endpoint.Host,
		"x-amz-date":   amzDate,
	}
	if credentials.SessionToken != "" {
		headers["x-amz-security-token"] = credentials.SessionToken
	}
	signed := make([]string, 0, len(headers))
	for name := range headers {
		signed = append(signed, name)
	}
	sort.Strings(signed)
	var canonicalHeaders strings.Builder
	for _, name := range signed {
		canonicalHeaders.WriteString(name + ":" + strings.Join(strings.Fields(headers[name]), " ") + "\n")
	}
	path := endpoint.EscapedPath()
	if path == "" {
		path = "/"
	}
	bodyHash := sha256.Sum256(body)
	canonicalRequest := strings.Join([]string{
		http.MethodPost, path, "", canonicalHeaders.String(), strings.Join(signed, ";"), hex.EncodeToString(bodyHash[:]),
	}, "\n")
	scope := date + "/" + region + "/sts/aws4_request"
	requestHash := sha256.Sum256([]byte(canonicalRequest))
	stringToSign := strings.Join([]string{"AWS4-HMAC-SHA256", amzDate, scope, hex.EncodeToString(requestHash[:])}, "\n")
	key := []byte("AWS4" + credentials.SecretAccessKey)
	for _, part := range []string{date, region, "sts", "aws4_request"} {
		key = hmacSHA256(key, part)
	}
	signature := hex.EncodeToString(hmacSHA256(key, stringToSign))
	for name, value := range headers {
		if name != "host" { // net/http sends the same value from the URL.
			request.Header.Set(name, value)
		}
	}
	request.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+credentials.AccessKeyID+"/"+scope+
		", SignedHeaders="+strings.Join(signed, ";")+", Signature="+signature)
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
