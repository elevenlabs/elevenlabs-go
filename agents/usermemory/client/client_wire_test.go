package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	agents "github.com/elevenlabs/elevenlabs-go/agents"
	core "github.com/elevenlabs/elevenlabs-go/core"
	option "github.com/elevenlabs/elevenlabs-go/option"
)

func TestEraseWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireAgentsUsermemoryClient(t, 200, `{
  "erased_at_unix_secs": 123,
  "opted_out": true
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	var request agents.EraseUserMemoryRequestModel
	if err := json.Unmarshal([]byte(`{
  "agent_id": "value",
  "user_id": "value",
  "opt_out": true
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	result, err := client.Erase(context.Background(), string("value"), &request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualAgentsUsermemoryClient(gotResponse, []byte(`{
  "erased_at_unix_secs": 123,
  "opted_out": true
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "erased_at_unix_secs": 123,
  "opted_out": true
}`)
	}

	req := receiveWireAgentsUsermemoryClient(t, recorded)
	if req.Method != "POST" {
		t.Fatalf("method: got %q want %q", req.Method, "POST")
	}
	if req.Path != "/v1/convai/agents/value/user-memory/erase" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/convai/agents/value/user-memory/erase")
	}
	wantBody, err := json.Marshal(&request)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	if !wireJSONContainsAgentsUsermemoryClient(req.Body, wantBody) {
		t.Fatalf("request body mismatch\n got: %s\nwant: %s", string(req.Body), string(wantBody))
	}
}

func TestEraseWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireAgentsUsermemoryClient(t, 422, `{
  "detail": [
    {
      "loc": [
        "value"
      ],
      "msg": "value",
      "type": "value"
    }
  ]
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
		option.WithMaxAttempts(1),
	))

	var request agents.EraseUserMemoryRequestModel
	if err := json.Unmarshal([]byte(`{
  "agent_id": "value",
  "user_id": "value",
  "opt_out": true
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	_, err := client.Erase(context.Background(), string("value"), &request)
	if err == nil {
		t.Fatal("expected an error for a 422 response")
	}
	var apiErr *core.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected a *core.APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 422 {
		t.Fatalf("status: got %d want %d", apiErr.StatusCode, 422)
	}
}

func TestExportWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireAgentsUsermemoryClient(t, 200, `{
  "agent_id": "value",
  "user_id": "value",
  "exported_at_unix_secs": 123,
  "entities": [
    {
      "id": "value",
      "name": "value",
      "type": "value",
      "is_user": true,
      "relations": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ],
      "facts": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ],
      "events": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ]
    }
  ]
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	var request agents.ExportUserMemoryRequestModel
	if err := json.Unmarshal([]byte(`{
  "agent_id": "value",
  "user_id": "value"
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	result, err := client.Export(context.Background(), string("value"), &request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualAgentsUsermemoryClient(gotResponse, []byte(`{
  "agent_id": "value",
  "user_id": "value",
  "exported_at_unix_secs": 123,
  "entities": [
    {
      "id": "value",
      "name": "value",
      "type": "value",
      "is_user": true,
      "relations": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ],
      "facts": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ],
      "events": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ]
    }
  ]
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "agent_id": "value",
  "user_id": "value",
  "exported_at_unix_secs": 123,
  "entities": [
    {
      "id": "value",
      "name": "value",
      "type": "value",
      "is_user": true,
      "relations": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ],
      "facts": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ],
      "events": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ]
    }
  ]
}`)
	}

	req := receiveWireAgentsUsermemoryClient(t, recorded)
	if req.Method != "POST" {
		t.Fatalf("method: got %q want %q", req.Method, "POST")
	}
	if req.Path != "/v1/convai/agents/value/user-memory/export" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/convai/agents/value/user-memory/export")
	}
	wantBody, err := json.Marshal(&request)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	if !wireJSONContainsAgentsUsermemoryClient(req.Body, wantBody) {
		t.Fatalf("request body mismatch\n got: %s\nwant: %s", string(req.Body), string(wantBody))
	}
}

func TestExportWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireAgentsUsermemoryClient(t, 422, `{
  "detail": [
    {
      "loc": [
        "value"
      ],
      "msg": "value",
      "type": "value"
    }
  ]
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
		option.WithMaxAttempts(1),
	))

	var request agents.ExportUserMemoryRequestModel
	if err := json.Unmarshal([]byte(`{
  "agent_id": "value",
  "user_id": "value"
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	_, err := client.Export(context.Background(), string("value"), &request)
	if err == nil {
		t.Fatal("expected an error for a 422 response")
	}
	var apiErr *core.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected a *core.APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 422 {
		t.Fatalf("status: got %d want %d", apiErr.StatusCode, 422)
	}
}

type wireRequestAgentsUsermemoryClient struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   []byte
}

// serveWireAgentsUsermemoryClient records the request inside the handler, where the body is still readable,
// and answers with the given status and JSON body.
func serveWireAgentsUsermemoryClient(t *testing.T, status int, responseBody string) (*httptest.Server, <-chan wireRequestAgentsUsermemoryClient) {
	t.Helper()
	recorded := make(chan wireRequestAgentsUsermemoryClient, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case recorded <- wireRequestAgentsUsermemoryClient{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header.Clone(), Body: body}:
		default:
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if responseBody != "" {
			_, _ = w.Write([]byte(responseBody))
		}
	}))
	t.Cleanup(server.Close)
	return server, recorded
}

func receiveWireAgentsUsermemoryClient(t *testing.T, recorded <-chan wireRequestAgentsUsermemoryClient) wireRequestAgentsUsermemoryClient {
	t.Helper()
	select {
	case req := <-recorded:
		return req
	default:
		t.Fatal("expected a request to reach the test server")
		return wireRequestAgentsUsermemoryClient{}
	}
}

// wireJSONContainsAgentsUsermemoryClient reports whether got holds every field of want with the same value;
// the client owns the stream flag, so it is not compared.
func wireJSONContainsAgentsUsermemoryClient(got, want []byte) bool {
	var gotObject, wantObject map[string]any
	if json.Unmarshal(got, &gotObject) != nil || json.Unmarshal(want, &wantObject) != nil {
		return wireJSONBytesEqualAgentsUsermemoryClient(got, want)
	}
	for key, wantValue := range wantObject {
		if key == "stream" {
			continue
		}
		if gotValue, ok := gotObject[key]; !ok || !reflect.DeepEqual(gotValue, wantValue) {
			return false
		}
	}
	return true
}

// setWireValueAgentsUsermemoryClient sets a named string, int or float field, or the value a pointer field points to.
func setWireValueAgentsUsermemoryClient(t *testing.T, target any, value any) {
	t.Helper()
	field := reflect.ValueOf(target).Elem()
	if field.Kind() == reflect.Ptr {
		field.Set(reflect.New(field.Type().Elem()))
		field = field.Elem()
	}
	switch typed := value.(type) {
	case string:
		field.SetString(typed)
	case int:
		field.SetInt(int64(typed))
	case float64:
		field.SetFloat(typed)
	default:
		t.Fatalf("unsupported value %T", value)
	}
}

func wireJSONBytesEqualAgentsUsermemoryClient(got, want []byte) bool {
	var gotValue any
	var wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		return false
	}
	if err := json.Unmarshal(want, &wantValue); err != nil {
		return false
	}
	return reflect.DeepEqual(gotValue, wantValue)
}
