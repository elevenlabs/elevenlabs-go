package conversations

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

	core "github.com/elevenlabs/elevenlabs-go/core"
	option "github.com/elevenlabs/elevenlabs-go/option"
	reception "github.com/elevenlabs/elevenlabs-go/reception"
)

func TestListWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireReceptionConversations(t, 200, `{
  "conversations": [
    {
      "conversation_id": "value",
      "workspace_id": "value",
      "agent_id": "value",
      "channel": "phone",
      "direction": "inbound",
      "call_sid": "value",
      "status": "initiated",
      "start_time_unix_secs": 123,
      "call_duration_secs": 123,
      "usage": {
        "channels": [
          {
            "channel": "phone",
            "quantity": 9.99
          }
        ],
        "llm_tokens": [
          {
            "charge_type": "llm_input_tokens",
            "model": "gpt-4o-mini",
            "quantity": 9.99
          }
        ],
        "state": "within_allowance"
      },
      "analysis": {
        "title": "value",
        "summary": "value",
        "intent": "value",
        "priority": "emergency",
        "is_spam": true
      }
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	agentIdValue := string("value")
	cursorValue := string("value")
	pageSizeValue := int(100)
	callStartAfterUnixValue := int(123)
	callStartBeforeUnixValue := int(123)
	request := &reception.ListConversationsRequest{
		AgentId:             &agentIdValue,
		Cursor:              &cursorValue,
		PageSize:            &pageSizeValue,
		CallStartAfterUnix:  &callStartAfterUnixValue,
		CallStartBeforeUnix: &callStartBeforeUnixValue,
		XiWorkspaceId:       "value",
	}
	result, err := client.List(context.Background(), request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionConversations(gotResponse, []byte(`{
  "conversations": [
    {
      "conversation_id": "value",
      "workspace_id": "value",
      "agent_id": "value",
      "channel": "phone",
      "direction": "inbound",
      "call_sid": "value",
      "status": "initiated",
      "start_time_unix_secs": 123,
      "call_duration_secs": 123,
      "usage": {
        "channels": [
          {
            "channel": "phone",
            "quantity": 9.99
          }
        ],
        "llm_tokens": [
          {
            "charge_type": "llm_input_tokens",
            "model": "gpt-4o-mini",
            "quantity": 9.99
          }
        ],
        "state": "within_allowance"
      },
      "analysis": {
        "title": "value",
        "summary": "value",
        "intent": "value",
        "priority": "emergency",
        "is_spam": true
      }
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "conversations": [
    {
      "conversation_id": "value",
      "workspace_id": "value",
      "agent_id": "value",
      "channel": "phone",
      "direction": "inbound",
      "call_sid": "value",
      "status": "initiated",
      "start_time_unix_secs": 123,
      "call_duration_secs": 123,
      "usage": {
        "channels": [
          {
            "channel": "phone",
            "quantity": 9.99
          }
        ],
        "llm_tokens": [
          {
            "charge_type": "llm_input_tokens",
            "model": "gpt-4o-mini",
            "quantity": 9.99
          }
        ],
        "state": "within_allowance"
      },
      "analysis": {
        "title": "value",
        "summary": "value",
        "intent": "value",
        "priority": "emergency",
        "is_spam": true
      }
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)
	}

	req := receiveWireReceptionConversations(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/reception/conversations" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/conversations")
	}
	if got := req.Query.Get("agent_id"); got != "value" {
		t.Fatalf("query %s: got %q want %q", "agent_id", got, "value")
	}
	if got := req.Query.Get("cursor"); got != "value" {
		t.Fatalf("query %s: got %q want %q", "cursor", got, "value")
	}
	if got := req.Query.Get("page_size"); got != "100" {
		t.Fatalf("query %s: got %q want %q", "page_size", got, "100")
	}
	if got := req.Query.Get("call_start_after_unix"); got != "123" {
		t.Fatalf("query %s: got %q want %q", "call_start_after_unix", got, "123")
	}
	if got := req.Query.Get("call_start_before_unix"); got != "123" {
		t.Fatalf("query %s: got %q want %q", "call_start_before_unix", got, "123")
	}
	if got := req.Header.Get("xi-workspace-id"); got != "value" {
		t.Fatalf("header %s: got %q want %q", "xi-workspace-id", got, "value")
	}
}

func TestListWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionConversations(t, 422, `{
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

	agentIdValue := string("value")
	cursorValue := string("value")
	pageSizeValue := int(100)
	callStartAfterUnixValue := int(123)
	callStartBeforeUnixValue := int(123)
	request := &reception.ListConversationsRequest{
		AgentId:             &agentIdValue,
		Cursor:              &cursorValue,
		PageSize:            &pageSizeValue,
		CallStartAfterUnix:  &callStartAfterUnixValue,
		CallStartBeforeUnix: &callStartBeforeUnixValue,
		XiWorkspaceId:       "value",
	}
	_, err := client.List(context.Background(), request)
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

func TestGetWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireReceptionConversations(t, 200, `{
  "conversation_id": "value",
  "workspace_id": "value",
  "agent_id": "value",
  "channel": "phone",
  "direction": "inbound",
  "call_sid": "value",
  "status": "initiated",
  "start_time_unix_secs": 123,
  "call_duration_secs": 123,
  "usage": {
    "channels": [
      {
        "channel": "phone",
        "quantity": 9.99
      }
    ],
    "llm_tokens": [
      {
        "charge_type": "llm_input_tokens",
        "model": "gpt-4o-mini",
        "quantity": 9.99
      }
    ],
    "state": "within_allowance"
  },
  "analysis": {
    "title": "value",
    "summary": "value",
    "intent": "value",
    "priority": "emergency",
    "is_spam": true
  },
  "recording_available": true,
  "transcript": [
    {
      "role": "receptionist",
      "message": "value",
      "time_in_call_secs": 123
    }
  ],
  "messages": [
    {
      "message_id": "value",
      "body": "value",
      "from_name": "value",
      "from_phone": "value",
      "phone_verified": true,
      "label": "value",
      "priority": "emergency",
      "created_at_unix": 123
    }
  ],
  "knowledge_gaps": [
    {
      "knowledge_gap_id": "value",
      "question": "value",
      "answer": "value",
      "status": "open",
      "created_at_unix": 123
    }
  ]
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	request := &reception.GetConversationsRequest{
		XiWorkspaceId: "value",
	}
	result, err := client.Get(context.Background(), string("value"), request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionConversations(gotResponse, []byte(`{
  "conversation_id": "value",
  "workspace_id": "value",
  "agent_id": "value",
  "channel": "phone",
  "direction": "inbound",
  "call_sid": "value",
  "status": "initiated",
  "start_time_unix_secs": 123,
  "call_duration_secs": 123,
  "usage": {
    "channels": [
      {
        "channel": "phone",
        "quantity": 9.99
      }
    ],
    "llm_tokens": [
      {
        "charge_type": "llm_input_tokens",
        "model": "gpt-4o-mini",
        "quantity": 9.99
      }
    ],
    "state": "within_allowance"
  },
  "analysis": {
    "title": "value",
    "summary": "value",
    "intent": "value",
    "priority": "emergency",
    "is_spam": true
  },
  "recording_available": true,
  "transcript": [
    {
      "role": "receptionist",
      "message": "value",
      "time_in_call_secs": 123
    }
  ],
  "messages": [
    {
      "message_id": "value",
      "body": "value",
      "from_name": "value",
      "from_phone": "value",
      "phone_verified": true,
      "label": "value",
      "priority": "emergency",
      "created_at_unix": 123
    }
  ],
  "knowledge_gaps": [
    {
      "knowledge_gap_id": "value",
      "question": "value",
      "answer": "value",
      "status": "open",
      "created_at_unix": 123
    }
  ]
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "conversation_id": "value",
  "workspace_id": "value",
  "agent_id": "value",
  "channel": "phone",
  "direction": "inbound",
  "call_sid": "value",
  "status": "initiated",
  "start_time_unix_secs": 123,
  "call_duration_secs": 123,
  "usage": {
    "channels": [
      {
        "channel": "phone",
        "quantity": 9.99
      }
    ],
    "llm_tokens": [
      {
        "charge_type": "llm_input_tokens",
        "model": "gpt-4o-mini",
        "quantity": 9.99
      }
    ],
    "state": "within_allowance"
  },
  "analysis": {
    "title": "value",
    "summary": "value",
    "intent": "value",
    "priority": "emergency",
    "is_spam": true
  },
  "recording_available": true,
  "transcript": [
    {
      "role": "receptionist",
      "message": "value",
      "time_in_call_secs": 123
    }
  ],
  "messages": [
    {
      "message_id": "value",
      "body": "value",
      "from_name": "value",
      "from_phone": "value",
      "phone_verified": true,
      "label": "value",
      "priority": "emergency",
      "created_at_unix": 123
    }
  ],
  "knowledge_gaps": [
    {
      "knowledge_gap_id": "value",
      "question": "value",
      "answer": "value",
      "status": "open",
      "created_at_unix": 123
    }
  ]
}`)
	}

	req := receiveWireReceptionConversations(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/reception/conversations/value" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/conversations/value")
	}
	if got := req.Header.Get("xi-workspace-id"); got != "value" {
		t.Fatalf("header %s: got %q want %q", "xi-workspace-id", got, "value")
	}
}

func TestGetWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionConversations(t, 422, `{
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

	request := &reception.GetConversationsRequest{
		XiWorkspaceId: "value",
	}
	_, err := client.Get(context.Background(), string("value"), request)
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

type wireRequestReceptionConversations struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   []byte
}

// serveWireReceptionConversations records the request inside the handler, where the body is still readable,
// and answers with the given status and JSON body.
func serveWireReceptionConversations(t *testing.T, status int, responseBody string) (*httptest.Server, <-chan wireRequestReceptionConversations) {
	t.Helper()
	recorded := make(chan wireRequestReceptionConversations, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case recorded <- wireRequestReceptionConversations{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header.Clone(), Body: body}:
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

func receiveWireReceptionConversations(t *testing.T, recorded <-chan wireRequestReceptionConversations) wireRequestReceptionConversations {
	t.Helper()
	select {
	case req := <-recorded:
		return req
	default:
		t.Fatal("expected a request to reach the test server")
		return wireRequestReceptionConversations{}
	}
}

// wireJSONContainsReceptionConversations reports whether got holds every field of want with the same value;
// the client owns the stream flag, so it is not compared.
func wireJSONContainsReceptionConversations(got, want []byte) bool {
	var gotObject, wantObject map[string]any
	if json.Unmarshal(got, &gotObject) != nil || json.Unmarshal(want, &wantObject) != nil {
		return wireJSONBytesEqualReceptionConversations(got, want)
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

// setWireValueReceptionConversations sets a named string, int or float field, or the value a pointer field points to.
func setWireValueReceptionConversations(t *testing.T, target any, value any) {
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

func wireJSONBytesEqualReceptionConversations(got, want []byte) bool {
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
