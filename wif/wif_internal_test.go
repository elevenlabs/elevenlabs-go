package wif

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const sourceJWS = "eyJhbGciOiJub25lIn0.eyJpc3MiOiJpc3N1ZXIiLCJzdWIiOiJ3b3JrbG9hZCJ9.c2ln"

func clearSourceEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"ELEVENLABS_API_KEY", "ELEVENLABS_WIF_CONFIG", "ELEVENLABS_TEST_CLOCK_PATH",
		"ACTIONS_ID_TOKEN_REQUEST_URL", "ACTIONS_ID_TOKEN_REQUEST_TOKEN", "GCE_METADATA_HOST",
		"AZURE_POD_IDENTITY_AUTHORITY_HOST", "IDENTITY_ENDPOINT", "AWS_REGION", "AWS_DEFAULT_REGION",
		"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN", "AWS_ENDPOINT_URL_STS",
		"AWS_EC2_METADATA_SERVICE_ENDPOINT", "AWS_CONTAINER_CREDENTIALS_FULL_URI",
		"AWS_CONTAINER_CREDENTIALS_RELATIVE_URI", "AWS_CONTAINER_AUTHORIZATION_TOKEN",
		"AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE", "AWS_WEB_IDENTITY_TOKEN_FILE",
	} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
}

// exchangeServer answers /v1/oidc/token with fresh access tokens and counts the requests.
type exchangeServer struct {
	*httptest.Server
	exchanges atomic.Int32
	body      func(n int32) (int, string)
}

func newExchangeServer(t *testing.T) *exchangeServer {
	s := &exchangeServer{}
	s.body = func(n int32) (int, string) {
		return 200, fmt.Sprintf(`{"access_token":"at-%d","expires_in":3600,"issued_token_type":"urn:ietf:params:oauth:token-type:access_token","token_type":"Bearer","scope":"s"}`, n)
	}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := s.exchanges.Add(1)
		status, body := s.body(n)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	return s
}

func testCredentials(t *testing.T, source TokenSource) *Credentials {
	t.Helper()
	credentials, err := NewCredentials(Options{
		Pool:        "urn:elevenlabs-xi:workload_identity_federation:pool-test",
		Resource:    "urn:elevenlabs-xi:api_key:key-test",
		TokenSource: source,
	})
	if err != nil {
		t.Fatal(err)
	}
	return credentials
}

func testExchanger(t *testing.T, server *exchangeServer, source TokenSource) (*exchanger, *[]time.Duration) {
	x := newExchanger(server.URL, testCredentials(t, source), http.DefaultTransport)
	var sleeps []time.Duration
	x.sleep = func(d time.Duration) { sleeps = append(sleeps, d) }
	return x, &sleeps
}

func wantCategory(t *testing.T, err error, category string) *Error {
	t.Helper()
	var wifErr *Error
	if !errors.As(err, &wifErr) || wifErr.Category != category {
		t.Fatalf("got %v, want a %s error", err, category)
	}
	return wifErr
}

func shortFetchTimeout(t *testing.T) {
	previous := fetchTimeout
	fetchTimeout = 50 * time.Millisecond
	t.Cleanup(func() { fetchTimeout = previous })
}

// --- a source that never answers

func TestAHungSourceFailsTheAttemptAtItsDeadline(t *testing.T) {
	shortFetchTimeout(t)
	release := make(chan struct{})
	defer close(release)
	start := time.Now()
	_, err := fetchSourceToken(context.Background(), TokenSourceFunc(func(context.Context) (string, error) {
		<-release
		return sourceJWS, nil
	}))
	wifErr := wantCategory(t, err, CategorySourceTokenUnavailable)
	if !strings.Contains(wifErr.Error(), "callback source did not answer within 0.05 s") || time.Since(start) > time.Second {
		t.Fatalf("got %q after %v", wifErr, time.Since(start))
	}
}

func TestTheExchangeRetriesPastAHungSource(t *testing.T) {
	shortFetchTimeout(t)
	server := newExchangeServer(t)
	var calls atomic.Int32
	x, _ := testExchanger(t, server, TokenSourceFunc(func(ctx context.Context) (string, error) {
		if calls.Add(1) == 1 {
			<-ctx.Done()
			return "", ctx.Err()
		}
		return sourceJWS, nil
	}))
	if _, err := x.exchange(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || server.exchanges.Load() != 1 {
		t.Fatalf("source calls %d, exchanges %d", calls.Load(), server.exchanges.Load())
	}
}

func TestASourceThatAlwaysHangsDoesNotWedgeLaterExchanges(t *testing.T) {
	shortFetchTimeout(t)
	server := newExchangeServer(t)
	var hang atomic.Bool
	hang.Store(true)
	x, _ := testExchanger(t, server, TokenSourceFunc(func(ctx context.Context) (string, error) {
		if hang.Load() {
			select {} // Ignores its context entirely.
		}
		return sourceJWS, nil
	}))
	manager := newTokenManager(x)
	_, err := manager.get(context.Background())
	wantCategory(t, err, CategorySourceTokenUnavailable)
	hang.Store(false)
	if _, err := manager.get(context.Background()); err != nil {
		t.Fatalf("a later refresh failed: %v", err)
	}
}

func TestACallbackSeesItsContextCancelledAtTheDeadline(t *testing.T) {
	shortFetchTimeout(t)
	cancelled := make(chan struct{})
	_, _ = fetchSourceToken(context.Background(), TokenSourceFunc(func(ctx context.Context) (string, error) {
		<-ctx.Done()
		close(cancelled)
		return "", ctx.Err()
	}))
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("the callback's context was not cancelled")
	}
}

// --- source failures no retry can fix

func TestASourceNoRetryCanFixIsCalledOnce(t *testing.T) {
	server := newExchangeServer(t)
	var calls atomic.Int32
	x, sleeps := testExchanger(t, server, TokenSourceFunc(func(context.Context) (string, error) {
		calls.Add(1)
		return "", sourceMisconfigured("X is unset or empty")
	}))
	_, err := x.exchange(context.Background())
	wantCategory(t, err, CategorySourceTokenUnavailable)
	if calls.Load() != 1 || len(*sleeps) != 0 || server.exchanges.Load() != 0 {
		t.Fatalf("source calls %d, sleeps %v, exchanges %d", calls.Load(), *sleeps, server.exchanges.Load())
	}
}

func TestASourceFailureThatMayPassIsStillRetried(t *testing.T) {
	clearSourceEnv(t)
	server := newExchangeServer(t)
	for name, source := range map[string]TokenSource{
		"missing file": &FileSource{Path: filepath.Join(t.TempDir(), "missing")},
		"non-JWS":      TokenSourceFunc(func(context.Context) (string, error) { return "not-a-jws", nil }),
		"error":        TokenSourceFunc(func(context.Context) (string, error) { return "", errors.New("boom") }),
	} {
		x, sleeps := testExchanger(t, server, source)
		_, err := x.exchange(context.Background())
		wantCategory(t, err, CategorySourceTokenUnavailable)
		if len(*sleeps) != 2 {
			t.Errorf("%s: %d retries, want 2", name, len(*sleeps))
		}
	}
}

func TestAnUnsetEnvVarDoesNotWaitOutTheRetries(t *testing.T) {
	clearSourceEnv(t)
	server := newExchangeServer(t)
	x, sleeps := testExchanger(t, server, &EnvSource{Name: "WIF_TEST_UNSET"})
	_, err := x.exchange(context.Background())
	wantCategory(t, err, CategorySourceTokenUnavailable)
	if len(*sleeps) != 0 {
		t.Fatalf("waited %v", *sleeps)
	}
}

// --- the exchange response

func TestA200WithoutScopeIsAccepted(t *testing.T) {
	server := newExchangeServer(t)
	server.body = func(int32) (int, string) {
		return 200, `{"access_token":"at","expires_in":60,"issued_token_type":"x","token_type":"Bearer"}`
	}
	x, _ := testExchanger(t, server, TokenSourceFunc(func(context.Context) (string, error) { return sourceJWS, nil }))
	result, err := x.exchange(context.Background())
	if err != nil || result.scope != "" || result.accessToken != "at" {
		t.Fatalf("got %+v, %v", result, err)
	}
}

func TestA200WithAMissingOrNonStringRequiredFieldIsMalformed(t *testing.T) {
	for _, body := range []string{
		`{"access_token":"at","expires_in":60,"token_type":"Bearer"}`,
		`{"access_token":"at","expires_in":60,"issued_token_type":"x","token_type":null}`,
		`{"access_token":"at","expires_in":60,"issued_token_type":{},"token_type":"Bearer"}`,
		`{"access_token":"at","expires_in":60,"issued_token_type":"","token_type":"Bearer"}`,
		`{"access_token":"at","expires_in":60,"issued_token_type":"x","token_type":1}`,
	} {
		server := newExchangeServer(t)
		server.body = func(int32) (int, string) { return 200, body }
		x, _ := testExchanger(t, server, TokenSourceFunc(func(context.Context) (string, error) { return sourceJWS, nil }))
		_, err := x.exchange(context.Background())
		wantCategory(t, err, CategoryExchangeUnavailable)
	}
}

func TestASourceTokenTheExchangeEchoesBackIsRedacted(t *testing.T) {
	server := newExchangeServer(t)
	server.body = func(int32) (int, string) {
		return 400, `{"error":"invalid_grant","error_description":"bad token ` + sourceJWS + `"}`
	}
	x, _ := testExchanger(t, server, TokenSourceFunc(func(context.Context) (string, error) { return sourceJWS, nil }))
	_, err := x.exchange(context.Background())
	wifErr := wantCategory(t, err, CategoryExchangeRejected)
	if strings.Contains(wifErr.Error(), sourceJWS) || strings.Contains(wifErr.OAuthErrorDescription, sourceJWS) {
		t.Fatal("the source token reached the error")
	}
	want := "ElevenLabs WIF token exchange rejected (invalid_grant): bad token [redacted] Source token: iss=issuer aud=None sub=workload"
	if wifErr.Error() != want {
		t.Fatalf("got %q", wifErr.Error())
	}
}

// --- URLs and hosts from the environment

func TestEnvironmentURLsAreValidatedBeforeAnyRequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	defer server.Close()
	port := server.URL[strings.LastIndex(server.URL, ":"):]
	cases := []struct {
		name   string
		env    map[string]string
		source TokenSource
	}{
		{"plain http github request URL", map[string]string{
			"ACTIONS_ID_TOKEN_REQUEST_URL": "http://example.com" + port, "ACTIONS_ID_TOKEN_REQUEST_TOKEN": "t",
		}, &GitHubActionsSource{Audience: "a"}},
		{"gce metadata host with a path", map[string]string{"GCE_METADATA_HOST": "127.0.0.1" + port + "/x"}, &GCPSource{Audience: "a"}},
		{"gce metadata host with user info", map[string]string{"GCE_METADATA_HOST": "evil@127.0.0.1" + port}, &GCPSource{Audience: "a"}},
		{"gce metadata host with a space", map[string]string{"GCE_METADATA_HOST": "a b"}, &GCPSource{Audience: "a"}},
		{"azure override that is not a URL", map[string]string{"AZURE_POD_IDENTITY_AUTHORITY_HOST": "127.0.0.1" + port}, &AzureSource{Audience: "a"}},
		{"plain http sts endpoint", map[string]string{
			"AWS_REGION": "us-east-1", "AWS_ACCESS_KEY_ID": "k", "AWS_SECRET_ACCESS_KEY": "s",
			"AWS_ENDPOINT_URL_STS": "http://sts.example.com" + port,
		}, &AWSSource{Audience: "a"}},
		{"sts endpoint with a query", map[string]string{
			"AWS_REGION": "us-east-1", "AWS_ACCESS_KEY_ID": "k", "AWS_SECRET_ACCESS_KEY": "s",
			"AWS_ENDPOINT_URL_STS": server.URL + "/?x=1",
		}, &AWSSource{Audience: "a"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clearSourceEnv(t)
			for name, value := range c.env {
				t.Setenv(name, value)
			}
			_, err := fetchSourceToken(context.Background(), c.source)
			if wifErr := wantCategory(t, err, CategorySourceTokenUnavailable); !wifErr.isPermanent() {
				t.Fatalf("%q is retried", wifErr)
			}
		})
	}
	if requests.Load() != 0 {
		t.Fatalf("%d requests sent", requests.Load())
	}
}

func TestAGCEMetadataHostWithAPortIsUsed(t *testing.T) {
	clearSourceEnv(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Metadata-Flavor") != "Google" || r.URL.Query().Get("audience") != "aud" || r.URL.Query().Get("format") != "full" {
			w.WriteHeader(400)
			return
		}
		_, _ = w.Write([]byte(sourceJWS))
	}))
	defer server.Close()
	t.Setenv("GCE_METADATA_HOST", strings.TrimPrefix(server.URL, "http://"))
	token, err := fetchSourceToken(context.Background(), &GCPSource{Audience: "aud"})
	if err != nil || token != sourceJWS {
		t.Fatalf("got %q, %v", token, err)
	}
}

// --- platforms the cloud sources do not cover

func TestAnIRSAPodFailsAtOnceInsteadOfSigningAsTheNodeRole(t *testing.T) {
	clearSourceEnv(t)
	var requests atomic.Int32
	imds := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	defer imds.Close()
	t.Setenv("AWS_EC2_METADATA_SERVICE_ENDPOINT", imds.URL)
	t.Setenv("AWS_WEB_IDENTITY_TOKEN_FILE", "/var/run/secrets/eks.amazonaws.com/serviceaccount/token")
	_, err := fetchSourceToken(context.Background(), &AWSSource{Audience: "a"})
	wifErr := wantCategory(t, err, CategorySourceTokenUnavailable)
	if !wifErr.isPermanent() || !strings.Contains(wifErr.Error(), "use a file source") || requests.Load() != 0 {
		t.Fatalf("got %q after %d requests", wifErr, requests.Load())
	}
}

func TestExplicitCredentialsStillWinNextToAnIRSATokenFile(t *testing.T) {
	clearSourceEnv(t)
	t.Setenv("AWS_WEB_IDENTITY_TOKEN_FILE", "/token")
	t.Setenv("AWS_ACCESS_KEY_ID", "k")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "s")
	if err := rejectIRSA(); err != nil {
		t.Fatal(err)
	}
}

func TestAppServiceFailsAtOnce(t *testing.T) {
	clearSourceEnv(t)
	t.Setenv("IDENTITY_ENDPOINT", "http://127.0.0.1:41741/msi/token")
	_, err := fetchSourceToken(context.Background(), &AzureSource{Audience: "a"})
	if wifErr := wantCategory(t, err, CategorySourceTokenUnavailable); !wifErr.isPermanent() || !strings.Contains(wifErr.Error(), "use a callback source") {
		t.Fatalf("got %q", wifErr)
	}
}

func TestAnExplicitIMDSHostIsStillCalled(t *testing.T) {
	clearSourceEnv(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"access_token":"` + sourceJWS + `"}`))
	}))
	defer server.Close()
	t.Setenv("IDENTITY_ENDPOINT", "http://127.0.0.1:41741/msi/token")
	t.Setenv("AZURE_POD_IDENTITY_AUTHORITY_HOST", server.URL)
	if _, err := fetchSourceToken(context.Background(), &AzureSource{Audience: "a"}); err != nil {
		t.Fatal(err)
	}
}

// --- AWS container credentials

func TestARelativeURIIsAPathOnTheECSAgent(t *testing.T) {
	got, err := containerRelativeURL("/v2/credentials/abc")
	if err != nil || got != "http://169.254.170.2/v2/credentials/abc" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestARelativeURIThatCouldMoveTheHostIsRejected(t *testing.T) {
	for _, relative := range []string{"", "creds", "@evil.example/creds", ":8080/creds", ".evil.example/creds", "evil.example/creds"} {
		if _, err := containerRelativeURL(relative); err == nil {
			t.Errorf("%q accepted", relative)
		}
	}
}

func TestAFullURIMayBeHTTPSLoopbackOrAContainerAddress(t *testing.T) {
	for _, uri := range []string{
		"https://creds.example/x", "http://127.0.0.1:9000/x", "http://localhost/x", "http://[::1]/x",
		"http://169.254.170.2/x", "http://169.254.170.23/v1/credentials", "http://[fd00:ec2::23]/v1/credentials",
	} {
		if err := requireContainerURI(uri); err != nil {
			t.Errorf("%s refused: %v", uri, err)
		}
	}
}

func TestAnyOtherFullURIIsRejected(t *testing.T) {
	for _, uri := range []string{"http://creds.example/x", "http://169.254.169.254/x", "ftp://127.0.0.1/x", "/relative", "http://127.0.0.1.evil.example/x"} {
		if err := requireContainerURI(uri); err == nil {
			t.Errorf("%s accepted", uri)
		}
	}
}

func TestTheAuthorizationTokenFileWinsOverTheEnv(t *testing.T) {
	clearSourceEnv(t)
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte("from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE", path)
	t.Setenv("AWS_CONTAINER_AUTHORIZATION_TOKEN", "from-env")
	if got, err := containerAuthorization(); err != nil || got != "from-file" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestAnUnusableAuthorizationTokenFileIsRejected(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty")
	large := filepath.Join(dir, "large")
	_ = os.WriteFile(empty, []byte(" \n"), 0o600)
	_ = os.WriteFile(large, []byte(strings.Repeat("a", maxSourceTokenBytes+1)), 0o600)
	for _, path := range []string{empty, large, filepath.Join(dir, "missing")} {
		clearSourceEnv(t)
		t.Setenv("AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE", path)
		if _, err := containerAuthorization(); err == nil {
			t.Errorf("%s accepted", filepath.Base(path))
		}
	}
}

// --- the WIF clock

func fakeClocks(t *testing.T, readings ...[2]float64) {
	previous := readClocks
	i := 0
	readClocks = func() (float64, float64) {
		r := readings[i]
		i++
		return r[0], r[1]
	}
	clockMu.Lock()
	lastClock = nil
	clockMu.Unlock()
	t.Cleanup(func() {
		readClocks = previous
		clockMu.Lock()
		lastClock = nil
		clockMu.Unlock()
	})
}

func TestTakesTheLargerStepOfTheTwoClocksAndNeverGoesBack(t *testing.T) {
	fakeClocks(t,
		[2]float64{100, 5000},
		[2]float64{101, 5600}, // Suspended: the monotonic clock stood still while the wall clock moved.
		[2]float64{102, 4000}, // The wall clock was set back.
		[2]float64{102, 4000},
	)
	var got []float64
	for range 4 {
		got = append(got, suspendAwareNow())
	}
	want := []float64{100, 700, 701, 701}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestATokenIsRefreshedAfterTheHostWasSuspendedPastItsExpiry(t *testing.T) {
	clearSourceEnv(t)
	fakeClocks(t, [2]float64{0, 1000}, [2]float64{0, 1000}, [2]float64{1, 4700}, [2]float64{1, 4700}, [2]float64{1, 4700}, [2]float64{1, 4700})
	server := newExchangeServer(t)
	x, _ := testExchanger(t, server, TokenSourceFunc(func(context.Context) (string, error) { return sourceJWS, nil }))
	manager := newTokenManager(x)
	first, err := manager.get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	second, err := manager.get(context.Background())
	if err != nil || second == first || server.exchanges.Load() != 2 {
		t.Fatalf("got %q then %q, %d exchanges, %v", first, second, server.exchanges.Load(), err)
	}
}

// --- configuration

func TestConfigRulesMatchTheOtherSDKs(t *testing.T) {
	base := `"type":"elevenlabs_workload_identity_federation","pool":"urn:elevenlabs-xi:workload_identity_federation:p","resource":"urn:elevenlabs-xi:api_key:k"`
	cases := map[string]string{
		`{` + base + `,"version":1,"token_source":{"type":"env","name":"X"},"extra":1}`:        "unknown field config.extra",
		`{` + base + `,"version":2,"token_source":{"type":"env","name":"X"}}`:                  "version must be 1",
		`{` + base + `,"version":1,"token_source":{"type":"env","name":"X","path":"p"}}`:       "unknown field token_source.path",
		`{` + base + `,"version":1,"token_source":{"type":"k8s"}}`:                             "token_source.type must be one of aws, azure, env, file, gcp, github_actions",
		`{` + base + `,"version":1,"token_source":{"type":"file","path":"t","format":"json"}}`: "token_source.json_field is required",
		`{` + base + `,"version":1,"scope":"","token_source":{"type":"env","name":"X"}}`:       "scope must be a non-empty string",
		`[]`: "the config must be a JSON object",
	}
	for config, want := range cases {
		_, err := CredentialsFromConfig([]byte(config), "")
		if wifErr := wantCategory(t, err, CategoryConfigInvalid); wifErr.Error() != "ElevenLabs WIF config_invalid: "+want {
			t.Errorf("got %q, want %q", wifErr, want)
		}
	}
}

func TestARelativeFilePathIsRelativeToTheConfigFile(t *testing.T) {
	dir := t.TempDir()
	config := `{"type":"elevenlabs_workload_identity_federation","version":1,` +
		`"pool":"urn:elevenlabs-xi:workload_identity_federation:p","resource":"urn:elevenlabs-xi:api_key:k",` +
		`"token_source":{"type":"file","path":"token"}}`
	path := filepath.Join(dir, "wif.json")
	_ = os.WriteFile(path, []byte(config), 0o600)
	credentials, err := CredentialsFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := credentials.source.(*FileSource).Path; got != filepath.Join(dir, "token") {
		t.Fatalf("path %q", got)
	}
}

func TestABuiltInSourceWithoutAnAudienceUsesThePool(t *testing.T) {
	source := &GCPSource{}
	credentials := testCredentials(t, source)
	if got := credentials.source.(*GCPSource).Audience; got != credentials.pool || source.Audience != "" {
		t.Fatalf("audience %q, caller's source changed to %q", got, source.Audience)
	}
}

// --- proxies

type recordingTransport struct {
	paths []string
}

func (r *recordingTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	r.paths = append(r.paths, request.Method+" "+request.URL.Path)
	return http.DefaultTransport.RoundTrip(request)
}

func TestMetadataRequestsSkipTheProxyAndInternetOnesKeepIt(t *testing.T) {
	if metadataHTTP.Transport.(*http.Transport).Proxy != nil || internetHTTP.Transport.(*http.Transport).Proxy == nil {
		t.Fatal("metadata requests must not use HTTP_PROXY; GitHub and STS must")
	}
	clearSourceEnv(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest/api/token":
			_, _ = w.Write([]byte("imds-session"))
		case "/latest/meta-data/placement/region":
			_, _ = w.Write([]byte("us-east-1"))
		case "/latest/meta-data/iam/security-credentials/":
			_, _ = w.Write([]byte("role"))
		case "/latest/meta-data/iam/security-credentials/role", "/ecs/credentials":
			_, _ = w.Write([]byte(`{"AccessKeyId":"k","SecretAccessKey":"s","Token":"t"}`))
		case "/sts":
			_, _ = w.Write([]byte(`<GetWebIdentityTokenResponse><GetWebIdentityTokenResult><WebIdentityToken>` + sourceJWS + `</WebIdentityToken></GetWebIdentityTokenResult></GetWebIdentityTokenResponse>`))
		case "/metadata/identity/oauth2/token":
			_, _ = w.Write([]byte(`{"access_token":"` + sourceJWS + `"}`))
		case "/github":
			_, _ = w.Write([]byte(`{"value":"` + sourceJWS + `"}`))
		default:
			_, _ = w.Write([]byte(sourceJWS))
		}
	}))
	defer server.Close()

	metadata, internet := &recordingTransport{}, &recordingTransport{}
	previousMetadata, previousInternet := metadataHTTP, internetHTTP
	metadataHTTP, internetHTTP = &http.Client{Transport: metadata}, &http.Client{Transport: internet}
	defer func() { metadataHTTP, internetHTTP = previousMetadata, previousInternet }()

	t.Setenv("GCE_METADATA_HOST", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("AZURE_POD_IDENTITY_AUTHORITY_HOST", server.URL)
	t.Setenv("ACTIONS_ID_TOKEN_REQUEST_URL", server.URL+"/github")
	t.Setenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN", "request-token")
	t.Setenv("AWS_EC2_METADATA_SERVICE_ENDPOINT", server.URL)
	t.Setenv("AWS_ENDPOINT_URL_STS", server.URL+"/sts")
	for _, source := range []TokenSource{&GCPSource{Audience: "a"}, &AzureSource{Audience: "a"}, &GitHubActionsSource{Audience: "a"}, &AWSSource{Audience: "a"}} {
		if _, err := fetchSourceToken(context.Background(), source); err != nil {
			t.Fatalf("%s: %v", describeSource(source), err)
		}
	}
	t.Setenv("AWS_CONTAINER_CREDENTIALS_FULL_URI", server.URL+"/ecs/credentials")
	t.Setenv("AWS_REGION", "us-east-1")
	if _, err := fetchSourceToken(context.Background(), &AWSSource{Audience: "a"}); err != nil {
		t.Fatalf("aws over ECS: %v", err)
	}

	wantMetadata := []string{
		"GET /computeMetadata/v1/instance/service-accounts/default/identity",
		"GET /metadata/identity/oauth2/token",
		"PUT /latest/api/token",
		"GET /latest/meta-data/placement/region",
		"GET /latest/meta-data/iam/security-credentials/",
		"GET /latest/meta-data/iam/security-credentials/role",
		"GET /ecs/credentials",
	}
	wantInternet := []string{"GET /github", "POST /sts", "POST /sts"}
	if strings.Join(metadata.paths, ",") != strings.Join(wantMetadata, ",") || strings.Join(internet.paths, ",") != strings.Join(wantInternet, ",") {
		t.Fatalf("direct: %v\nproxied: %v", metadata.paths, internet.paths)
	}
}

func TestASlowSourceDoesNotEatIntoTheNewTokensLifetime(t *testing.T) {
	clearSourceEnv(t)
	clock := filepath.Join(t.TempDir(), "clock")
	_ = os.WriteFile(clock, []byte("1000"), 0o600)
	t.Setenv("ELEVENLABS_TEST_CLOCK_PATH", clock)
	server := newExchangeServer(t)
	server.body = func(n int32) (int, string) {
		return 200, fmt.Sprintf(`{"access_token":"at-%d","expires_in":60,"issued_token_type":"x","token_type":"Bearer"}`, n)
	}
	var calls atomic.Int32
	x, _ := testExchanger(t, server, TokenSourceFunc(func(context.Context) (string, error) {
		if calls.Add(1) == 1 {
			_ = os.WriteFile(clock, []byte("1100"), 0o600) // The fetch took longer than the token will live.
		}
		return sourceJWS, nil
	}))
	manager := newTokenManager(x)
	token, err := manager.get(context.Background())
	if err != nil || token != "at-1" || server.exchanges.Load() != 1 {
		t.Fatalf("got %q after %d exchanges, %v", token, server.exchanges.Load(), err)
	}
	if manager.expiresAt != 1160 {
		t.Fatalf("expires at %v, want the send time plus expires_in", manager.expiresAt)
	}
}

// --- auth_error in WebSocket frames

func frame(final bool, opcode byte, payload string, mask *[4]byte) []byte {
	first := opcode
	if final {
		first |= 0x80
	}
	out := []byte{first}
	maskBit := byte(0)
	if mask != nil {
		maskBit = 0x80
	}
	switch n := len(payload); {
	case n < 126:
		out = append(out, maskBit|byte(n))
	case n < 1<<16:
		out = append(out, maskBit|126, byte(n>>8), byte(n))
	default:
		out = append(out, maskBit|127, 0, 0, 0, 0, byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
	}
	data := []byte(payload)
	if mask != nil {
		out = append(out, mask[:]...)
		for i := range data {
			data[i] ^= mask[i%4]
		}
	}
	return append(out, data...)
}

func watched(stream []byte, oneByteAtATime bool) bool {
	fired := false
	w := &authErrorWatcher{onAuthError: func() { fired = true }}
	if oneByteAtATime {
		for i := range stream {
			w.feed(stream[i : i+1])
		}
	} else {
		w.feed(stream)
	}
	return fired
}

func TestTheWatcherFindsAuthErrorInEveryFraming(t *testing.T) {
	const authError = `{"message_type": "auth_error", "error": "You must be authenticated to use this endpoint."}`
	half := len(authError) / 2
	cases := map[string][]byte{
		"one frame": frame(true, frameOpcodeText, authError, nil),
		"after other messages": append(append(frame(true, frameOpcodeText, `{"message_type":"session_started"}`, nil),
			frame(true, frameOpcodeBinary, "audio", nil)...), frame(true, frameOpcodeText, authError, nil)...),
		"fragmented with a ping between": append(append(frame(false, frameOpcodeText, authError[:half], nil),
			frame(true, 0x9, "ping", nil)...), frame(true, frameOpcodeContinuation, authError[half:], nil)...),
		"in three fragments": append(append(frame(false, frameOpcodeText, authError[:10], nil),
			frame(false, frameOpcodeContinuation, authError[10:half], nil)...), frame(true, frameOpcodeContinuation, authError[half:], nil)...),
		"masked": frame(true, frameOpcodeText, authError, &[4]byte{1, 2, 3, 4}),
	}
	for name, stream := range cases {
		for _, byByte := range []bool{false, true} {
			if !watched(stream, byByte) {
				t.Errorf("%s (byte by byte %v): auth_error missed", name, byByte)
			}
		}
	}
}

func TestTheWatcherIgnoresWhatIsNotAnAuthError(t *testing.T) {
	const authError = `{"message_type":"auth_error"}`
	cases := map[string][]byte{
		"a binary message":          append(frame(false, frameOpcodeBinary, authError[:5], nil), frame(true, frameOpcodeContinuation, authError[5:], nil)...),
		"another message type":      frame(true, frameOpcodeText, `{"message_type":"partial_transcript","text":"auth_error"}`, nil),
		"an oversized text message": frame(true, frameOpcodeText, `{"message_type":"auth_error","pad":"`+strings.Repeat("x", maxWatchedFrame)+`"}`, nil),
		"an unfinished message":     frame(false, frameOpcodeText, authError, nil),
	}
	for name, stream := range cases {
		if watched(stream, false) {
			t.Errorf("%s: fired", name)
		}
	}
}
