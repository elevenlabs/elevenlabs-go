package wif

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	grantType        = "urn:ietf:params:oauth:grant-type:token-exchange"
	subjectTokenType = "urn:ietf:params:oauth:token-type:jwt"
	exchangeTimeout  = 10 * time.Second
	maxRetryAfter    = 10 * time.Second
	jitter           = 0.2
	maxExchangeBody  = 1 << 20
)

var (
	transientWaits = []time.Duration{500 * time.Millisecond, time.Second}
	rateLimitWaits = []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}
)

type exchangeResult struct {
	accessToken string
	expiresIn   float64
	scope       string
	// sentAt is the WIF clock when the successful request was sent, after the source fetch and earlier
	// attempts; expires_in counts from no earlier than that.
	sentAt float64
}

// exchanger POSTs to /v1/oidc/token with the spec's retries. Safe for concurrent use.
type exchanger struct {
	url      string
	pool     string
	resource string
	scope    string
	source   TokenSource
	client   *http.Client
	sleep    func(time.Duration)
}

// newExchanger sends through transport, the one API requests use: reaching the API may need its TLS roots, mTLS,
// proxy or dialer.
func newExchanger(baseURL string, credentials *Credentials, transport http.RoundTripper) *exchanger {
	return &exchanger{
		url:      strings.TrimRight(baseURL, "/") + "/v1/oidc/token",
		pool:     credentials.pool,
		resource: credentials.resource,
		scope:    credentials.scope,
		source:   credentials.source,
		client: &http.Client{
			Transport:     transport,
			Timeout:       exchangeTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		sleep: time.Sleep,
	}
}

type transientError struct{ err *Error }

func (e *transientError) Error() string { return e.err.Error() }

type rateLimitedError struct{ retryAfter *time.Duration }

func (e *rateLimitedError) Error() string { return "rate limited" }

func (x *exchanger) exchange(ctx context.Context) (exchangeResult, error) {
	transientRetries, rateLimitRetries := 0, 0
	for {
		result, err := x.attempt(ctx)
		if err == nil {
			return result, nil
		}
		var wait time.Duration
		var rateLimited *rateLimitedError
		var transient *transientError
		switch {
		case errors.As(err, &rateLimited):
			if rateLimitRetries >= len(rateLimitWaits) {
				return exchangeResult{}, exchangeUnavailable("rate limited (HTTP 429)")
			}
			if rateLimited.retryAfter != nil {
				wait = *rateLimited.retryAfter
			} else {
				wait = withJitter(rateLimitWaits[rateLimitRetries])
			}
			rateLimitRetries++
		case errors.As(err, &transient):
			if transientRetries >= len(transientWaits) {
				return exchangeResult{}, transient.err
			}
			wait = withJitter(transientWaits[transientRetries])
			transientRetries++
		default:
			return exchangeResult{}, err
		}
		x.sleep(wait)
	}
}

func (x *exchanger) attempt(ctx context.Context) (exchangeResult, error) {
	subjectToken, err := fetchSourceToken(ctx, x.source)
	if err != nil {
		wifErr := err.(*Error)
		if wifErr.isPermanent() {
			return exchangeResult{}, wifErr
		}
		return exchangeResult{}, &transientError{wifErr}
	}

	form := url.Values{
		"grant_type":         {grantType},
		"subject_token":      {subjectToken},
		"subject_token_type": {subjectTokenType},
		"audience":           {x.pool},
		"resource":           {x.resource},
	}
	if x.scope != "" {
		form.Set("scope", x.scope)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, x.url, strings.NewReader(form.Encode()))
	if err != nil {
		return exchangeResult{}, configInvalid("the client base URL is not a URL")
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	sentAt, err := now()
	if err != nil {
		return exchangeResult{}, err
	}
	response, err := x.client.Do(request)
	if err != nil {
		return exchangeResult{}, &transientError{exchangeUnavailable(transportFailure(err))}
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxExchangeBody))
	if err != nil {
		return exchangeResult{}, &transientError{exchangeUnavailable(transportFailure(err))}
	}

	status := response.StatusCode
	switch {
	case status == http.StatusOK:
		result, err := parseSuccess(body)
		result.sentAt = sentAt
		return result, err
	case status == http.StatusBadRequest:
		return exchangeResult{}, rejected(body, subjectToken)
	case status == http.StatusTooManyRequests:
		return exchangeResult{}, &rateLimitedError{retryAfter(response)}
	case status >= 500:
		return exchangeResult{}, &transientError{exchangeUnavailable(fmt.Sprintf("HTTP %d", status))}
	}
	return exchangeResult{}, exchangeUnavailable(fmt.Sprintf("HTTP %d", status))
}

// transportFailure names the kind of failure only: transport errors carry URLs, which must not reach messages.
func transportFailure(err error) string {
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return "timed out"
	}
	return "request failed"
}

func withJitter(d time.Duration) time.Duration {
	return time.Duration(float64(d) * (1 - jitter + 2*jitter*rand.Float64()))
}

func retryAfter(response *http.Response) *time.Duration {
	seconds, err := strconv.ParseFloat(strings.TrimSpace(response.Header.Get("Retry-After")), 64)
	if err != nil || seconds != seconds {
		return nil
	}
	wait := time.Duration(seconds * float64(time.Second))
	wait = min(max(wait, 0), maxRetryAfter)
	return &wait
}

func parseSuccess(body []byte) (exchangeResult, error) {
	malformed := exchangeUnavailable("malformed 200 response")
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil || fields == nil {
		return exchangeResult{}, malformed
	}
	var token string
	var expiresIn float64
	if json.Unmarshal(fields["access_token"], &token) != nil || token == "" ||
		json.Unmarshal(fields["expires_in"], &expiresIn) != nil || expiresIn <= 0 {
		return exchangeResult{}, malformed
	}
	for _, required := range []string{"issued_token_type", "token_type"} {
		var value string
		if json.Unmarshal(fields[required], &value) != nil || value == "" {
			return exchangeResult{}, malformed
		}
	}
	// Optional in RFC 8693 when it matches the request, and only logged.
	scope := ""
	if raw, ok := fields["scope"]; ok && string(raw) != "null" {
		if json.Unmarshal(raw, &scope) != nil {
			scope = string(raw)
		}
	}
	return exchangeResult{accessToken: token, expiresIn: expiresIn, scope: scope}, nil
}

func rejected(body []byte, subjectToken string) *Error {
	var fields map[string]any
	_ = json.Unmarshal(body, &fields) // A non-JSON 400 is still a rejection.
	// A server that echoes the submitted token must not turn it into an error field or a logged message.
	redact := func(key string) (string, bool) {
		value, ok := fields[key].(string)
		return strings.ReplaceAll(value, subjectToken, "[redacted]"), ok
	}
	oauthError, hasError := redact("error")
	description, hasDescription := redact("error_description")
	message := fmt.Sprintf("ElevenLabs WIF token exchange rejected (%s): %s",
		orNone(oauthError, hasError), orNone(description, hasDescription))
	if claims := unverifiedClaims(subjectToken); claims != nil {
		claim := func(key string) string {
			value, ok := claims[key]
			if !ok {
				return "None"
			}
			if s, ok := value.(string); ok {
				return s
			}
			encoded, _ := json.Marshal(value)
			return string(encoded)
		}
		message += " Source token: iss=" + claim("iss") + " aud=" + claim("aud") + " sub=" + claim("sub")
	}
	return &Error{
		Category:              CategoryExchangeRejected,
		OAuthError:            oauthError,
		OAuthErrorDescription: description,
		message:               message,
	}
}

func orNone(value string, ok bool) string {
	if !ok {
		return "None"
	}
	return value
}

// unverifiedClaims is the source token's payload, decoded without verification, for error messages only.
func unverifiedClaims(token string) map[string]any {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return nil
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return nil
	}
	var claims map[string]any
	if json.Unmarshal(payload, &claims) != nil {
		return nil
	}
	return claims
}
