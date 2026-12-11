package wif_test

// Runs the shared WIF conformance scenarios against the real SDK.
//
// Needs the conformance repo: WIF_CONFORMANCE_DIR (default ../../wif-conformance) with Go installed, or
// WIF_CONFORMANCE_URL pointing at an already running fake server plus WIF_CONFORMANCE_DIR for the scenarios.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/elevenlabs/elevenlabs-go/client"
	"github.com/elevenlabs/elevenlabs-go/core"
	"github.com/elevenlabs/elevenlabs-go/option"
	speechtotext "github.com/elevenlabs/elevenlabs-go/speechtotext/client"
	"github.com/elevenlabs/elevenlabs-go/types"
	"github.com/elevenlabs/elevenlabs-go/wif"
)

const clockStart = 1000.0

var conformanceEnv = []string{
	"ELEVENLABS_API_KEY",
	"ELEVENLABS_WIF_CONFIG",
	"ACTIONS_ID_TOKEN_REQUEST_URL",
	"ACTIONS_ID_TOKEN_REQUEST_TOKEN",
	"GCE_METADATA_HOST",
	"AZURE_POD_IDENTITY_AUTHORITY_HOST",
	"AWS_REGION",
	"AWS_DEFAULT_REGION",
	"AWS_ACCESS_KEY_ID",
	"AWS_SECRET_ACCESS_KEY",
	"AWS_SESSION_TOKEN",
	"AWS_ENDPOINT_URL_STS",
	"AWS_EC2_METADATA_SERVICE_ENDPOINT",
	"AWS_CONTAINER_CREDENTIALS_FULL_URI",
	"AWS_CONTAINER_CREDENTIALS_RELATIVE_URI",
	"AWS_CONTAINER_AUTHORIZATION_TOKEN",
	"AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE",
	"AWS_WEB_IDENTITY_TOKEN_FILE",
	"IDENTITY_ENDPOINT",
}

type scenario struct {
	ID     string                     `json:"id"`
	Pool   string                     `json:"pool"`
	Scope  string                     `json:"scope"`
	Source map[string]any             `json:"source"`
	Driver driverHalf                 `json:"driver"`
	Raw    map[string]json.RawMessage `json:"-"`
}

type driverHalf struct {
	Client    string            `json:"client"`
	APIKey    string            `json:"api_key"`
	EnvConfig bool              `json:"env_config"`
	Env       map[string]string `json:"env"`
	Steps     []step            `json:"steps"`
}

type step struct {
	Call         string          `json:"call"`
	Parallel     int             `json:"parallel"`
	AdvanceClock *float64        `json:"advance_clock"`
	WebSocket    string          `json:"websocket"`
	Expect       json.RawMessage `json:"expect"`
}

func (s step) expected() string {
	if len(s.Expect) == 0 {
		return "ok"
	}
	var text string
	if json.Unmarshal(s.Expect, &text) == nil {
		return text
	}
	return string(s.Expect)
}

func conformanceDir() string {
	if dir := os.Getenv("WIF_CONFORMANCE_DIR"); dir != "" {
		return dir
	}
	for _, candidate := range []string{"../../wif-conformance", "../../../wif-conformance"} {
		if _, err := os.Stat(filepath.Join(candidate, "go.mod")); err == nil {
			abs, _ := filepath.Abs(candidate)
			return abs
		}
	}
	return "../../wif-conformance"
}

func startFakeServer(t *testing.T, dir string) string {
	if url := os.Getenv("WIF_CONFORMANCE_URL"); url != "" {
		return url
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		t.Skipf("conformance repo not found at %s", dir)
	}
	binary := filepath.Join(t.TempDir(), "wif-fake-server")
	build := exec.Command("go", "build", "-o", binary, "./cmd/wif-fake-server")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building the fake server: %v\n%s", err, out)
	}
	server := exec.Command(binary)
	stdout, err := server.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = server.Process.Kill()
		_ = server.Wait()
	})
	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatalf("reading the fake server's address: %v", err)
	}
	var listening struct {
		Listening string `json:"listening"`
	}
	if err := json.Unmarshal([]byte(line), &listening); err != nil {
		t.Fatalf("fake server printed %q", line)
	}
	return listening.Listening
}

func TestConformance(t *testing.T) {
	dir := conformanceDir()
	paths, _ := filepath.Glob(filepath.Join(dir, "scenarios", "*.json"))
	if len(paths) == 0 {
		t.Skipf("no scenarios at %s", dir)
	}
	sort.Strings(paths)
	serverURL := startFakeServer(t, dir)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var sc scenario
		if err := json.Unmarshal(data, &sc); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if err := json.Unmarshal(data, &sc.Raw); err != nil {
			t.Fatal(err)
		}
		t.Run(sc.ID, func(t *testing.T) { runScenario(t, serverURL, sc) })
	}
}

type conformanceRun struct {
	t        *testing.T
	sc       scenario
	server   string
	dir      string
	clock    string
	now      float64
	logs     *syncBuffer
	mu       sync.Mutex
	messages []string
}

func runScenario(t *testing.T, serverURL string, sc scenario) {
	run := &conformanceRun{t: t, sc: sc, server: serverURL, dir: t.TempDir(), logs: &syncBuffer{}}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(run.logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	setup := run.reset()
	opts := run.clientOptions(setup)
	resolved := core.NewRequestOptions(opts...)
	wif.ResolveAuth(resolved)

	for _, s := range sc.Driver.Steps {
		switch {
		case s.AdvanceClock != nil:
			run.writeClock(run.now + *s.AdvanceClock)
		case s.WebSocket != "":
			if got := run.openWebSocket(opts, s.WebSocket); got != s.expected() {
				t.Fatalf("websocket %s: got %s, want %s", s.WebSocket, got, s.expected())
			}
		default:
			n := max(s.Parallel, 1)
			outcomes := make([]string, n)
			var wg sync.WaitGroup
			for i := range outcomes {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					outcomes[i] = run.call(resolved, s.Call)
				}(i)
			}
			wg.Wait()
			for _, got := range outcomes {
				if got != s.expected() {
					t.Fatalf("%s: outcomes %v, want all %s", s.Call, outcomes, s.expected())
				}
			}
		}
	}
	run.checkReport()
}

func (r *conformanceRun) reset() map[string]any {
	serverHalf := make(map[string]json.RawMessage)
	for k, v := range r.sc.Raw {
		if k != "driver" {
			serverHalf[k] = v
		}
	}
	body, _ := json.Marshal(serverHalf)
	response, err := http.Post(r.server+"/_control/reset", "application/json", bytes.NewReader(body))
	if err != nil {
		r.t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		r.t.Fatalf("reset answered HTTP %d", response.StatusCode)
	}
	var setup struct {
		BaseURL     string            `json:"base_url"`
		Env         map[string]string `json:"env"`
		SourceToken string            `json:"source_token"`
	}
	if err := json.NewDecoder(response.Body).Decode(&setup); err != nil {
		r.t.Fatal(err)
	}

	for _, name := range conformanceEnv {
		r.t.Setenv(name, "")
		os.Unsetenv(name)
	}
	for name, value := range setup.Env {
		r.t.Setenv(name, value)
	}
	for name, value := range r.sc.Driver.Env {
		r.t.Setenv(name, value)
	}
	r.clock = filepath.Join(r.dir, "clock")
	r.writeClock(clockStart)
	r.t.Setenv("ELEVENLABS_TEST_CLOCK_PATH", r.clock)

	config := r.config(setup.SourceToken)
	data, _ := json.Marshal(config)
	configPath := filepath.Join(r.dir, "wif.json")
	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		r.t.Fatal(err)
	}
	if r.sc.Driver.EnvConfig {
		r.t.Setenv("ELEVENLABS_WIF_CONFIG", configPath)
	}
	return map[string]any{"base_url": setup.BaseURL, "config_path": configPath}
}

func (r *conformanceRun) config(sourceToken string) map[string]any {
	var tokenSource map[string]any
	if kind, _ := r.sc.Source["type"].(string); kind == "static" {
		if err := os.WriteFile(filepath.Join(r.dir, "source-token"), []byte(sourceToken), 0o600); err != nil {
			r.t.Fatal(err)
		}
		tokenSource = map[string]any{"type": "file", "path": "source-token"}
	} else {
		if kind == "github" {
			kind = "github_actions"
		}
		tokenSource = map[string]any{"type": kind}
		if audience, _ := r.sc.Source["audience"].(string); audience != "" {
			tokenSource["audience"] = audience
		}
	}
	var resource string
	_ = json.Unmarshal(r.sc.Raw["resource"], &resource)
	config := map[string]any{
		"type":         "elevenlabs_workload_identity_federation",
		"version":      1,
		"pool":         r.sc.Pool,
		"resource":     resource,
		"token_source": tokenSource,
	}
	if r.sc.Scope != "" {
		config["scope"] = r.sc.Scope
	}
	return config
}

func (r *conformanceRun) clientOptions(setup map[string]any) []option.RequestOption {
	opts := []option.RequestOption{option.WithBaseURL(setup["base_url"].(string))}
	if r.sc.Driver.Client == "api_key_arg" {
		key := r.sc.Driver.APIKey
		return append(opts, option.WithApiKey(&key))
	}
	credentials, err := wif.CredentialsFromFile(setup["config_path"].(string))
	if err != nil {
		r.t.Fatal(err)
	}
	return append(opts, option.WithWorkloadIdentity(credentials))
}

func (r *conformanceRun) writeClock(value float64) {
	r.now = value
	tmp := r.clock + ".tmp"
	if err := os.WriteFile(tmp, []byte(strconv.FormatFloat(value, 'f', -1, 64)), 0o600); err != nil {
		r.t.Fatal(err)
	}
	if err := os.Rename(tmp, r.clock); err != nil {
		r.t.Fatal(err)
	}
}

// call sends a request through the HTTP client and headers client.NewClient's resources use.
func (r *conformanceRun) call(options *core.RequestOptions, call string) string {
	method, path, _ := strings.Cut(call, " ")
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	request, err := http.NewRequest(method, options.BaseURL+path, nil)
	if err != nil {
		r.t.Fatal(err)
	}
	request.Header = options.ToHeader()
	response, err := httpClient.Do(request)
	return r.outcome(response, err)
}

func (r *conformanceRun) outcome(response *http.Response, err error) string {
	if err != nil {
		r.mu.Lock()
		r.messages = append(r.messages, err.Error())
		r.mu.Unlock()
		var wifErr *wif.Error
		if errors.As(err, &wifErr) {
			return wifErr.Category
		}
		return "error: " + err.Error()
	}
	response.Body.Close()
	if response.StatusCode < 300 {
		return "ok"
	}
	return strconv.Itoa(response.StatusCode)
}

// openWebSocket opens a socket through the SDK's own connect path and closes it right after the handshake.
func (r *conformanceRun) openWebSocket(opts []option.RequestOption, path string) string {
	if path != "/v1/speech-to-text/realtime" {
		r.t.Fatalf("no SDK connect path mapped for %s", path)
	}
	c := client.NewClient(opts...)
	format := "pcm_16000"
	socket, err := c.SpeechToText.Realtime(context.Background(), &speechtotext.SpeechToTextConnectRequest{
		ModelId:     types.SpeechToTextRealtimeModelIdScribeV2Realtime,
		AudioFormat: &format,
	}, option.WithoutWebSocketReconnect())
	if err != nil {
		return r.outcome(nil, err)
	}
	_ = socket.Close()
	return "ok"
}

func (r *conformanceRun) checkReport() {
	response, err := http.Get(r.server + "/_control/report")
	if err != nil {
		r.t.Fatal(err)
	}
	defer response.Body.Close()
	var report struct {
		Passed   bool     `json:"passed"`
		Failures []string `json:"failures"`
		Secrets  []string `json:"secrets"`
	}
	if err := json.NewDecoder(response.Body).Decode(&report); err != nil {
		r.t.Fatal(err)
	}
	if !report.Passed {
		r.t.Fatalf("conformance failures:\n%s", strings.Join(report.Failures, "\n"))
	}
	r.mu.Lock()
	visible := r.logs.String() + "\n" + strings.Join(r.messages, "\n")
	r.mu.Unlock()
	leaked := 0
	for _, secret := range report.Secrets {
		if secret != "" && strings.Contains(visible, secret) {
			leaked++
		}
	}
	// Report a count only: the failure message must not repeat the leaked values.
	if leaked > 0 {
		r.t.Fatalf("%d credential(s) leaked into logs or errors", leaked)
	}
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
