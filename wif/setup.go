// Package wif is workload identity federation: the client authenticates with a short-lived token exchanged from
// the workload's own ID token (GitHub Actions, GCP, Azure, AWS, a file, or a callback) instead of an API key.
//
// WebSocket servers reject a token in-band: they accept the handshake, send auth_error and close. The client then
// drops that token, so the next handshake exchanges a fresh one. Unlike the other SDKs, the generated sockets here
// reconnect on their own by default, and each reconnect after an auth_error costs one exchange; pass
// option.WithoutWebSocketReconnect to reconnect yourself instead.
package wif

import (
	"net/http"
	"os"

	"github.com/elevenlabs/elevenlabs-go/core"
)

const (
	apiKeyEnv      = "ELEVENLABS_API_KEY"
	defaultBaseURL = "https://api.elevenlabs.io"
)

// NewHTTPClient returns a copy of base (nil for a default client) that authenticates with the credentials. Pass
// it to option.WithHTTPClient when the client needs its own transport; option.WithWorkloadIdentity is the same
// with a default client. Requests through it work only once client.NewClient has bound it to the base URL.
func NewHTTPClient(credentials *Credentials, base *http.Client) *http.Client {
	t := &transport{credentials: credentials, base: baseTransport(base)}
	if credentials == nil {
		t.err = configInvalid("workload identity credentials are required")
	}
	return withTransport(base, t)
}

// ResolveAuth applies the credential precedence to client options: an API key or WIF credentials passed as an
// option, then ELEVENLABS_API_KEY, then the config file ELEVENLABS_WIF_CONFIG names. client.NewClient calls it.
//
// NewClient cannot return an error, so a WIF configuration error is returned by every request instead.
func ResolveAuth(options *core.RequestOptions) {
	if explicit := wifTransport(options.HTTPClient); explicit != nil {
		if options.ApiKey != nil {
			options.HTTPClient = withTransport(options.HTTPClient.(*http.Client), &transport{
				err: configInvalid("pass either an API key or workload identity credentials, not both"),
			})
			return
		}
		options.HTTPClient = withTransport(options.HTTPClient.(*http.Client), bind(explicit, options.BaseURL))
		return
	}
	if options.ApiKey != nil {
		logger().Debug("ElevenLabs credentials: argument")
		return
	}
	if key := os.Getenv(apiKeyEnv); key != "" {
		logger().Debug("ElevenLabs credentials: env " + apiKeyEnv)
		if os.Getenv(configEnv) != "" {
			logger().Warn(apiKeyEnv + " is set, so " + configEnv + " is ignored")
		}
		options.ApiKey = &key
		return
	}
	credentials, err := CredentialsFromEnv()
	if credentials == nil && err == nil {
		return
	}
	base := asHTTPClient(options.HTTPClient)
	t := &transport{credentials: credentials, base: baseTransport(base), err: err}
	if err == nil {
		t = bind(t, options.BaseURL)
	}
	options.HTTPClient = withTransport(base, t)
}

// bind returns a copy of an unbound transport with its own token cache for this base URL, so one option value can
// serve several clients.
func bind(t *transport, baseURL string) *transport {
	if t.err != nil {
		return t
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	if err := requireHTTPSOrLoopback(baseURL, "the client base URL"); err != nil {
		return &transport{err: err}
	}
	logger().Debug("ElevenLabs credentials: " + t.credentials.origin + " (pool " + t.credentials.pool + ")")
	return &transport{
		credentials: t.credentials,
		base:        t.base,
		manager:     newTokenManager(newExchanger(baseURL, t.credentials, t.base)),
	}
}

func wifTransport(client core.HTTPClient) *transport {
	if c, ok := client.(*http.Client); ok {
		if t, ok := c.Transport.(*transport); ok {
			return t
		}
	}
	return nil
}

// asHTTPClient keeps a custom core.HTTPClient in the request path; WebSocket handshakes need an *http.Client.
func asHTTPClient(client core.HTTPClient) *http.Client {
	switch c := client.(type) {
	case nil:
		return nil
	case *http.Client:
		return c
	default:
		return &http.Client{Transport: doerTransport{c}}
	}
}

type doerTransport struct{ doer core.HTTPClient }

func (d doerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return d.doer.Do(request)
}

func baseTransport(base *http.Client) http.RoundTripper {
	if base != nil && base.Transport != nil {
		if t, ok := base.Transport.(*transport); ok {
			return t.base
		}
		return base.Transport
	}
	return http.DefaultTransport
}

func withTransport(base *http.Client, t *transport) *http.Client {
	client := &http.Client{}
	if base != nil {
		*client = *base
	}
	client.Transport = t
	return client
}
