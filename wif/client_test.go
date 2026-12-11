package wif_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/elevenlabs/elevenlabs-go/client"
	"github.com/elevenlabs/elevenlabs-go/core"
	"github.com/elevenlabs/elevenlabs-go/option"
	speechtotext "github.com/elevenlabs/elevenlabs-go/speechtotext/client"
	"github.com/elevenlabs/elevenlabs-go/types"
	"github.com/elevenlabs/elevenlabs-go/wif"
)

const sourceJWS = "eyJhbGciOiJub25lIn0.eyJzdWIiOiJ3b3JrbG9hZCJ9.c2ln"

// fakeAPI is the exchange, one REST path and the realtime socket on loopback.
type fakeAPI struct {
	*httptest.Server
	exchanges   atomic.Int32
	apiRequests atomic.Int32
	// rejectUntil answers 401 invalid_wif_token to tokens issued up to this exchange.
	rejectUntil atomic.Int32
	// socketMessage is what the realtime socket sends before closing.
	socketMessage atomic.Value
	headers       chan http.Header
}

func newFakeAPI(t *testing.T) *fakeAPI {
	f := &fakeAPI{headers: make(chan http.Header, 16)}
	f.socketMessage.Store(`{"message_type":"session_started","session_id":"s"}`)
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/oidc/token":
			n := f.exchanges.Add(1)
			fmt.Fprintf(w, `{"access_token":"at-%d","expires_in":3600,"issued_token_type":"x","token_type":"Bearer"}`, n)
		case "/v1/speech-to-text/realtime":
			f.headers <- r.Header.Clone()
			var n int32
			_, _ = fmt.Sscanf(r.Header.Get("Authorization"), "Bearer at-%d", &n)
			if n <= f.rejectUntil.Load() {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"detail":{"status":"invalid_wif_token","message":"expired"}}`))
				return
			}
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			_ = conn.Write(r.Context(), websocket.MessageText, []byte(f.socketMessage.Load().(string)))
			_ = conn.Close(websocket.StatusPolicyViolation, "done")
		case "/v1/moved":
			http.Redirect(w, r, r.URL.Query().Get("to"), http.StatusFound)
		default:
			f.apiRequests.Add(1)
			f.headers <- r.Header.Clone()
			body, _ := io.ReadAll(r.Body)
			var n int32
			_, _ = fmt.Sscanf(r.Header.Get("Authorization"), "Bearer at-%d", &n)
			if n <= f.rejectUntil.Load() {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"detail":{"status":"invalid_wif_token","message":"expired"}}`))
				return
			}
			fmt.Fprintf(w, `{"body":%q}`, body)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

func credentials(t *testing.T) *wif.Credentials {
	t.Helper()
	c, err := wif.NewCredentials(wif.Options{
		Pool:     "urn:elevenlabs-xi:workload_identity_federation:pool-test",
		Resource: "urn:elevenlabs-xi:api_key:key-test",
		TokenSource: wif.TokenSourceFunc(func(context.Context) (string, error) {
			return sourceJWS, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func clearAuthEnv(t *testing.T) {
	for _, name := range []string{"ELEVENLABS_API_KEY", "ELEVENLABS_WIF_CONFIG", "ELEVENLABS_TEST_CLOCK_PATH"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
}

func resolved(opts ...option.RequestOption) *core.RequestOptions {
	options := core.NewRequestOptions(opts...)
	wif.ResolveAuth(options)
	return options
}

func send(t *testing.T, options *core.RequestOptions, body io.Reader) (*http.Response, error) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, options.BaseURL+"/v1/user", body)
	if err != nil {
		t.Fatal(err)
	}
	request.Header = options.ToHeader()
	request.Header.Set("xi-api-key", "sk_should_not_be_sent")
	return options.HTTPClient.Do(request)
}

func TestRequestsCarryTheBearerTokenAndNoAPIKey(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	t.Setenv("ELEVENLABS_API_KEY", "sk_leftover") // An explicit WIF option wins over the env (H1).
	response, err := send(t, resolved(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t))), nil)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	header := <-api.headers
	if header.Get("Authorization") != "Bearer at-1" || header.Get("xi-api-key") != "" {
		t.Fatalf("headers %v", header)
	}
}

func TestAnAPIKeyAndWorkloadIdentityTogetherAreRefusedWithoutARequest(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	key := "sk_test"
	_, err := send(t, resolved(option.WithBaseURL(api.URL), option.WithApiKey(&key), option.WithWorkloadIdentity(credentials(t))), nil)
	var wifErr *wif.Error
	if !errors.As(err, &wifErr) || wifErr.Category != wif.CategoryConfigInvalid {
		t.Fatalf("got %v", err)
	}
	if api.exchanges.Load() != 0 || api.apiRequests.Load() != 0 {
		t.Fatal("a request was sent")
	}
}

func TestAPlainHTTPBaseURLOffLoopbackIsRefused(t *testing.T) {
	clearAuthEnv(t)
	_, err := send(t, resolved(option.WithBaseURL("http://api.example.com"), option.WithWorkloadIdentity(credentials(t))), nil)
	var wifErr *wif.Error
	if !errors.As(err, &wifErr) || wifErr.Category != wif.CategoryConfigInvalid {
		t.Fatalf("got %v", err)
	}
}

func TestA401InvalidWIFTokenRetriesOnceWithTheSameBody(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	api.rejectUntil.Store(1)
	response, err := send(t, resolved(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t))), strings.NewReader("payload"))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != 200 || string(body) != `{"body":"payload"}` || api.exchanges.Load() != 2 {
		t.Fatalf("status %d, body %s, %d exchanges", response.StatusCode, body, api.exchanges.Load())
	}
}

func TestAFreshTokenThatIsRejectedAgainIsTokenRejected(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	api.rejectUntil.Store(100)
	_, err := send(t, resolved(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t))), nil)
	var wifErr *wif.Error
	if !errors.As(err, &wifErr) || wifErr.Category != wif.CategoryTokenRejected || api.apiRequests.Load() != 2 {
		t.Fatalf("got %v after %d requests", err, api.apiRequests.Load())
	}
}

func TestABodyThatCannotBeReplayedIsTokenRejected(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	api.rejectUntil.Store(1)
	stream := io.NopCloser(strings.NewReader("streamed")) // http.NewRequest sets no GetBody for this.
	_, err := send(t, resolved(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t))), stream)
	var wifErr *wif.Error
	if !errors.As(err, &wifErr) || wifErr.Category != wif.CategoryTokenRejected || api.apiRequests.Load() != 1 {
		t.Fatalf("got %v after %d requests", err, api.apiRequests.Load())
	}
}

func TestABadConfigFileFromTheEnvFailsEveryRequest(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	t.Setenv("ELEVENLABS_WIF_CONFIG", t.TempDir()+"/missing.json")
	options := resolved(option.WithBaseURL(api.URL))
	if options.ApiKey != nil {
		t.Fatal("an API key was set")
	}
	_, err := send(t, options, nil)
	var wifErr *wif.Error
	if !errors.As(err, &wifErr) || wifErr.Category != wif.CategoryConfigInvalid || api.apiRequests.Load() != 0 {
		t.Fatalf("got %v", err)
	}
}

func TestTheAPIKeyEnvWinsOverTheWIFConfigEnv(t *testing.T) {
	clearAuthEnv(t)
	t.Setenv("ELEVENLABS_API_KEY", "sk_env")
	t.Setenv("ELEVENLABS_WIF_CONFIG", "/does/not/matter.json")
	options := resolved()
	if options.ApiKey == nil || *options.ApiKey != "sk_env" || options.HTTPClient != nil {
		t.Fatalf("api key %v, http client %v", options.ApiKey, options.HTTPClient)
	}
}

// --- realtime auth_error under WIF

func connectRealtime(t *testing.T, c *client.Client) {
	t.Helper()
	format := "pcm_16000"
	socket, err := c.SpeechToText.Realtime(context.Background(), &speechtotext.SpeechToTextConnectRequest{
		ModelId:     types.SpeechToTextRealtimeModelIdScribeV2Realtime,
		AudioFormat: &format,
	}, option.WithoutWebSocketReconnect())
	if err != nil {
		t.Fatal(err)
	}
	disconnected := make(chan struct{})
	socket.OnDisconnected(func(core.DisconnectReason) { close(disconnected) })
	socket.Start()
	select {
	case <-disconnected:
	case <-time.After(5 * time.Second):
		t.Fatal("the socket did not close")
	}
}

func TestAnAuthErrorDropsTheTokenSoTheNextConnectExchangesAnew(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	api.socketMessage.Store(`{"message_type":"auth_error","error":"You must be authenticated to use this endpoint."}`)
	c := client.NewClient(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t)))
	connectRealtime(t, c)
	if header := <-api.headers; header.Get("Authorization") != "Bearer at-1" || header.Get("xi-api-key") != "" {
		t.Fatalf("handshake headers %v", header)
	}
	connectRealtime(t, c)
	if header := <-api.headers; header.Get("Authorization") != "Bearer at-2" || api.exchanges.Load() != 2 {
		t.Fatalf("second handshake %v after %d exchanges", header.Get("Authorization"), api.exchanges.Load())
	}
}

func TestAnAuthErrorAfterAHandshakeRetryStillDropsTheFreshToken(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	api.rejectUntil.Store(1) // The handshake with at-1 gets a 401, the retry with at-2 is accepted.
	api.socketMessage.Store(`{"message_type":"auth_error","error":"You must be authenticated to use this endpoint."}`)
	c := client.NewClient(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t)))
	connectRealtime(t, c)
	connectRealtime(t, c)
	<-api.headers
	<-api.headers
	if header := <-api.headers; header.Get("Authorization") != "Bearer at-3" || api.exchanges.Load() != 3 {
		t.Fatalf("third handshake %v after %d exchanges", header.Get("Authorization"), api.exchanges.Load())
	}
}

func TestASessionThatIsNotRejectedKeepsTheToken(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	c := client.NewClient(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t)))
	connectRealtime(t, c)
	connectRealtime(t, c)
	<-api.headers
	if header := <-api.headers; header.Get("Authorization") != "Bearer at-1" || api.exchanges.Load() != 1 {
		t.Fatalf("second handshake %v after %d exchanges", header.Get("Authorization"), api.exchanges.Load())
	}
}

// --- redirects

// The other host name matters: net/http itself strips Authorization only when the host name changes.
func TestARedirectToAnotherOriginDoesNotGetTheToken(t *testing.T) {
	var got atomic.Value
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.Store(r.Header.Clone())
	}))
	defer elsewhere.Close()
	clearAuthEnv(t)
	api := newFakeAPI(t)
	options := resolved(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t)))
	request, _ := http.NewRequest(http.MethodGet, api.URL+"/v1/moved?to="+url.QueryEscape(strings.Replace(elsewhere.URL, "127.0.0.1", "localhost", 1)+"/landing"), nil)
	request.Header = options.ToHeader()
	response, err := options.HTTPClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	header, _ := got.Load().(http.Header)
	if header == nil {
		t.Fatal("the redirect was not followed")
	}
	if header.Get("Authorization") != "" {
		t.Fatalf("the other origin got credentials: Authorization %q", header.Get("Authorization"))
	}
}

func TestARedirectWithinTheOriginKeepsTheToken(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	options := resolved(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t)))
	request, _ := http.NewRequest(http.MethodGet, api.URL+"/v1/moved?to="+url.QueryEscape(api.URL+"/v1/user"), nil)
	request.Header = options.ToHeader()
	response, err := options.HTTPClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if header := <-api.headers; header.Get("Authorization") != "Bearer at-1" {
		t.Fatalf("Authorization %q", header.Get("Authorization"))
	}
}

func TestAPerCallPlainHTTPBaseURLOffLoopbackGetsNoToken(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	c := client.NewClient(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t)))
	_, err := c.User.Get(context.Background(), &types.GetUserRequest{}, option.WithBaseURL("http://api.example.invalid"))
	var wifErr *wif.Error
	if !errors.As(err, &wifErr) || wifErr.Category != wif.CategoryConfigInvalid || api.exchanges.Load() != 0 {
		t.Fatalf("got %v after %d exchanges", err, api.exchanges.Load())
	}
}

// --- custom transports

type countingTransport struct {
	paths []string
}

func (c *countingTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	c.paths = append(c.paths, request.URL.Path)
	return http.DefaultTransport.RoundTrip(request)
}

func TestTheExchangeUsesTheCallersTransport(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	transport := &countingTransport{}
	options := resolved(option.WithBaseURL(api.URL), option.WithHTTPClient(wif.NewHTTPClient(credentials(t), &http.Client{Transport: transport})))
	response, err := send(t, options, nil)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if strings.Join(transport.paths, ",") != "/v1/oidc/token,/v1/user" {
		t.Fatalf("through the caller's transport: %v", transport.paths)
	}
}

func TestAnEnvConfigUsesTheClientsTransportForTheExchange(t *testing.T) {
	clearAuthEnv(t)
	api := newFakeAPI(t)
	dir := t.TempDir()
	_ = os.WriteFile(dir+"/token", []byte(sourceJWS), 0o600)
	_ = os.WriteFile(dir+"/wif.json", []byte(`{"type":"elevenlabs_workload_identity_federation","version":1,`+
		`"pool":"urn:elevenlabs-xi:workload_identity_federation:p","resource":"urn:elevenlabs-xi:api_key:k",`+
		`"token_source":{"type":"file","path":"token"}}`), 0o600)
	t.Setenv("ELEVENLABS_WIF_CONFIG", dir+"/wif.json")
	transport := &countingTransport{}
	options := resolved(option.WithBaseURL(api.URL), option.WithHTTPClient(&http.Client{Transport: transport}))
	response, err := send(t, options, nil)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if strings.Join(transport.paths, ",") != "/v1/oidc/token,/v1/user" {
		t.Fatalf("through the client's transport: %v", transport.paths)
	}
}

func TestALarge401ThatIsNotOursReachesTheCallerWhole(t *testing.T) {
	clearAuthEnv(t)
	large := `{"detail":"` + strings.Repeat("x", 100*1024) + `"}`
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/oidc/token" {
			fmt.Fprint(w, `{"access_token":"at-1","expires_in":3600,"issued_token_type":"x","token_type":"Bearer"}`)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(large))
	}))
	defer api.Close()
	options := resolved(option.WithBaseURL(api.URL), option.WithWorkloadIdentity(credentials(t)))
	request, _ := http.NewRequest(http.MethodGet, api.URL+"/v1/user", nil)
	response, err := options.HTTPClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized || string(body) != large {
		t.Fatalf("status %d, %d of %d body bytes", response.StatusCode, len(body), len(large))
	}
}
