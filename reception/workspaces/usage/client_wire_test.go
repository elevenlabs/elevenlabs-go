package usage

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
	workspaces "github.com/elevenlabs/elevenlabs-go/reception/workspaces"
)

func TestListWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireReceptionWorkspacesUsage(t, 200, `{
  "start_unix": 123,
  "end_unix": 123,
  "workspaces": [
    {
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
      "workspace_id": "value",
      "business_name": "value",
      "metadata": {
        "key": "value"
      },
      "phone_numbers": [
        "value"
      ],
      "receptionists": [
        {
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
          "agent_id": "value"
        }
      ]
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	cursorValue := string("value")
	pageSizeValue := int(100)
	request := &workspaces.ListUsageRequest{
		StartUnix: 123,
		EndUnix:   123,
		Cursor:    &cursorValue,
		PageSize:  &pageSizeValue,
	}
	result, err := client.List(context.Background(), request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionWorkspacesUsage(gotResponse, []byte(`{
  "start_unix": 123,
  "end_unix": 123,
  "workspaces": [
    {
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
      "workspace_id": "value",
      "business_name": "value",
      "metadata": {
        "key": "value"
      },
      "phone_numbers": [
        "value"
      ],
      "receptionists": [
        {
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
          "agent_id": "value"
        }
      ]
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "start_unix": 123,
  "end_unix": 123,
  "workspaces": [
    {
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
      "workspace_id": "value",
      "business_name": "value",
      "metadata": {
        "key": "value"
      },
      "phone_numbers": [
        "value"
      ],
      "receptionists": [
        {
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
          "agent_id": "value"
        }
      ]
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)
	}

	req := receiveWireReceptionWorkspacesUsage(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/reception/reseller/workspaces/usage" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/workspaces/usage")
	}
	if got := req.Query.Get("start_unix"); got != "123" {
		t.Fatalf("query %s: got %q want %q", "start_unix", got, "123")
	}
	if got := req.Query.Get("end_unix"); got != "123" {
		t.Fatalf("query %s: got %q want %q", "end_unix", got, "123")
	}
	if got := req.Query.Get("cursor"); got != "value" {
		t.Fatalf("query %s: got %q want %q", "cursor", got, "value")
	}
	if got := req.Query.Get("page_size"); got != "100" {
		t.Fatalf("query %s: got %q want %q", "page_size", got, "100")
	}
}

func TestListWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionWorkspacesUsage(t, 422, `{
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

	cursorValue := string("value")
	pageSizeValue := int(100)
	request := &workspaces.ListUsageRequest{
		StartUnix: 123,
		EndUnix:   123,
		Cursor:    &cursorValue,
		PageSize:  &pageSizeValue,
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

	server, recorded := serveWireReceptionWorkspacesUsage(t, 200, `{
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
  "workspace_id": "value",
  "business_name": "value",
  "metadata": {
    "key": "value"
  },
  "phone_numbers": [
    "value"
  ],
  "receptionists": [
    {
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
      "agent_id": "value"
    }
  ]
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	request := &workspaces.GetUsageRequest{
		StartUnix: 123,
		EndUnix:   123,
	}
	result, err := client.Get(context.Background(), string("value"), request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionWorkspacesUsage(gotResponse, []byte(`{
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
  "workspace_id": "value",
  "business_name": "value",
  "metadata": {
    "key": "value"
  },
  "phone_numbers": [
    "value"
  ],
  "receptionists": [
    {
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
      "agent_id": "value"
    }
  ]
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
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
  "workspace_id": "value",
  "business_name": "value",
  "metadata": {
    "key": "value"
  },
  "phone_numbers": [
    "value"
  ],
  "receptionists": [
    {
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
      "agent_id": "value"
    }
  ]
}`)
	}

	req := receiveWireReceptionWorkspacesUsage(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/reception/reseller/workspaces/value/usage" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/workspaces/value/usage")
	}
	if got := req.Query.Get("start_unix"); got != "123" {
		t.Fatalf("query %s: got %q want %q", "start_unix", got, "123")
	}
	if got := req.Query.Get("end_unix"); got != "123" {
		t.Fatalf("query %s: got %q want %q", "end_unix", got, "123")
	}
}

func TestGetWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionWorkspacesUsage(t, 422, `{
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

	request := &workspaces.GetUsageRequest{
		StartUnix: 123,
		EndUnix:   123,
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

type wireRequestReceptionWorkspacesUsage struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   []byte
}

// serveWireReceptionWorkspacesUsage records the request inside the handler, where the body is still readable,
// and answers with the given status and JSON body.
func serveWireReceptionWorkspacesUsage(t *testing.T, status int, responseBody string) (*httptest.Server, <-chan wireRequestReceptionWorkspacesUsage) {
	t.Helper()
	recorded := make(chan wireRequestReceptionWorkspacesUsage, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case recorded <- wireRequestReceptionWorkspacesUsage{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header.Clone(), Body: body}:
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

func receiveWireReceptionWorkspacesUsage(t *testing.T, recorded <-chan wireRequestReceptionWorkspacesUsage) wireRequestReceptionWorkspacesUsage {
	t.Helper()
	select {
	case req := <-recorded:
		return req
	default:
		t.Fatal("expected a request to reach the test server")
		return wireRequestReceptionWorkspacesUsage{}
	}
}

// wireJSONContainsReceptionWorkspacesUsage reports whether got holds every field of want with the same value;
// the client owns the stream flag, so it is not compared.
func wireJSONContainsReceptionWorkspacesUsage(got, want []byte) bool {
	var gotObject, wantObject map[string]any
	if json.Unmarshal(got, &gotObject) != nil || json.Unmarshal(want, &wantObject) != nil {
		return wireJSONBytesEqualReceptionWorkspacesUsage(got, want)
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

// setWireValueReceptionWorkspacesUsage sets a named string, int or float field, or the value a pointer field points to.
func setWireValueReceptionWorkspacesUsage(t *testing.T, target any, value any) {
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

func wireJSONBytesEqualReceptionWorkspacesUsage(got, want []byte) bool {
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
