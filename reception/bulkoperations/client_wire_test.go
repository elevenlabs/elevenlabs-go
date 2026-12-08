package bulkoperations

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

	server, recorded := serveWireReceptionBulkoperations(t, 200, `{
  "bulk_operations": [
    {
      "batch_id": "value",
      "operation": "value",
      "status": "pending",
      "error": {
        "code": "value",
        "message": "value"
      },
      "counts": {
        "total": 123,
        "succeeded": 123,
        "failed": 123,
        "pending": 123
      },
      "created_at_unix": 123,
      "updated_at_unix": 123,
      "completed_at_unix": 123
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
	request := &reception.ListBulkOperationsRequest{
		Cursor:   &cursorValue,
		PageSize: &pageSizeValue,
	}
	result, err := client.List(context.Background(), request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionBulkoperations(gotResponse, []byte(`{
  "bulk_operations": [
    {
      "batch_id": "value",
      "operation": "value",
      "status": "pending",
      "error": {
        "code": "value",
        "message": "value"
      },
      "counts": {
        "total": 123,
        "succeeded": 123,
        "failed": 123,
        "pending": 123
      },
      "created_at_unix": 123,
      "updated_at_unix": 123,
      "completed_at_unix": 123
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "bulk_operations": [
    {
      "batch_id": "value",
      "operation": "value",
      "status": "pending",
      "error": {
        "code": "value",
        "message": "value"
      },
      "counts": {
        "total": 123,
        "succeeded": 123,
        "failed": 123,
        "pending": 123
      },
      "created_at_unix": 123,
      "updated_at_unix": 123,
      "completed_at_unix": 123
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)
	}

	req := receiveWireReceptionBulkoperations(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/reception/reseller/bulk-operations" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/bulk-operations")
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

	server, _ := serveWireReceptionBulkoperations(t, 422, `{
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
	request := &reception.ListBulkOperationsRequest{
		Cursor:   &cursorValue,
		PageSize: &pageSizeValue,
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

func TestCreateWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireReceptionBulkoperations(t, 202, `{
  "batch_id": "value",
  "operation": "value",
  "status": "pending",
  "error": {
    "code": "value",
    "message": "value"
  },
  "counts": {
    "total": 123,
    "succeeded": 123,
    "failed": 123,
    "pending": 123
  },
  "created_at_unix": 123,
  "updated_at_unix": 123,
  "completed_at_unix": 123,
  "rows": [
    {
      "row": 123,
      "status": "pending",
      "workspace_id": "value",
      "error": {
        "code": "value",
        "message": "value"
      },
      "result": {
        "key": {}
      }
    }
  ]
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	var request reception.CreateBulkOperationRequest
	if err := json.Unmarshal([]byte(`{
  "operation": "value",
  "idempotency_key": "value",
  "rows": [
    {
      "key": {}
    }
  ]
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	result, err := client.Create(context.Background(), &request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionBulkoperations(gotResponse, []byte(`{
  "batch_id": "value",
  "operation": "value",
  "status": "pending",
  "error": {
    "code": "value",
    "message": "value"
  },
  "counts": {
    "total": 123,
    "succeeded": 123,
    "failed": 123,
    "pending": 123
  },
  "created_at_unix": 123,
  "updated_at_unix": 123,
  "completed_at_unix": 123,
  "rows": [
    {
      "row": 123,
      "status": "pending",
      "workspace_id": "value",
      "error": {
        "code": "value",
        "message": "value"
      },
      "result": {
        "key": {}
      }
    }
  ]
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "batch_id": "value",
  "operation": "value",
  "status": "pending",
  "error": {
    "code": "value",
    "message": "value"
  },
  "counts": {
    "total": 123,
    "succeeded": 123,
    "failed": 123,
    "pending": 123
  },
  "created_at_unix": 123,
  "updated_at_unix": 123,
  "completed_at_unix": 123,
  "rows": [
    {
      "row": 123,
      "status": "pending",
      "workspace_id": "value",
      "error": {
        "code": "value",
        "message": "value"
      },
      "result": {
        "key": {}
      }
    }
  ]
}`)
	}

	req := receiveWireReceptionBulkoperations(t, recorded)
	if req.Method != "POST" {
		t.Fatalf("method: got %q want %q", req.Method, "POST")
	}
	if req.Path != "/v1/reception/reseller/bulk-operations" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/bulk-operations")
	}
	wantBody, err := json.Marshal(&request)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	if !wireJSONContainsReceptionBulkoperations(req.Body, wantBody) {
		t.Fatalf("request body mismatch\n got: %s\nwant: %s", string(req.Body), string(wantBody))
	}
}

func TestCreateWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionBulkoperations(t, 422, `{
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

	var request reception.CreateBulkOperationRequest
	if err := json.Unmarshal([]byte(`{
  "operation": "value",
  "idempotency_key": "value",
  "rows": [
    {
      "key": {}
    }
  ]
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	_, err := client.Create(context.Background(), &request)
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

	server, recorded := serveWireReceptionBulkoperations(t, 200, `{
  "batch_id": "value",
  "operation": "value",
  "status": "pending",
  "error": {
    "code": "value",
    "message": "value"
  },
  "counts": {
    "total": 123,
    "succeeded": 123,
    "failed": 123,
    "pending": 123
  },
  "created_at_unix": 123,
  "updated_at_unix": 123,
  "completed_at_unix": 123,
  "rows": [
    {
      "row": 123,
      "status": "pending",
      "workspace_id": "value",
      "error": {
        "code": "value",
        "message": "value"
      },
      "result": {
        "key": {}
      }
    }
  ]
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	result, err := client.Get(context.Background(), string("value"))
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionBulkoperations(gotResponse, []byte(`{
  "batch_id": "value",
  "operation": "value",
  "status": "pending",
  "error": {
    "code": "value",
    "message": "value"
  },
  "counts": {
    "total": 123,
    "succeeded": 123,
    "failed": 123,
    "pending": 123
  },
  "created_at_unix": 123,
  "updated_at_unix": 123,
  "completed_at_unix": 123,
  "rows": [
    {
      "row": 123,
      "status": "pending",
      "workspace_id": "value",
      "error": {
        "code": "value",
        "message": "value"
      },
      "result": {
        "key": {}
      }
    }
  ]
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "batch_id": "value",
  "operation": "value",
  "status": "pending",
  "error": {
    "code": "value",
    "message": "value"
  },
  "counts": {
    "total": 123,
    "succeeded": 123,
    "failed": 123,
    "pending": 123
  },
  "created_at_unix": 123,
  "updated_at_unix": 123,
  "completed_at_unix": 123,
  "rows": [
    {
      "row": 123,
      "status": "pending",
      "workspace_id": "value",
      "error": {
        "code": "value",
        "message": "value"
      },
      "result": {
        "key": {}
      }
    }
  ]
}`)
	}

	req := receiveWireReceptionBulkoperations(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/reception/reseller/bulk-operations/value" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/bulk-operations/value")
	}
}

func TestGetWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionBulkoperations(t, 422, `{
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

	_, err := client.Get(context.Background(), string("value"))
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

type wireRequestReceptionBulkoperations struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   []byte
}

// serveWireReceptionBulkoperations records the request inside the handler, where the body is still readable,
// and answers with the given status and JSON body.
func serveWireReceptionBulkoperations(t *testing.T, status int, responseBody string) (*httptest.Server, <-chan wireRequestReceptionBulkoperations) {
	t.Helper()
	recorded := make(chan wireRequestReceptionBulkoperations, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case recorded <- wireRequestReceptionBulkoperations{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header.Clone(), Body: body}:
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

func receiveWireReceptionBulkoperations(t *testing.T, recorded <-chan wireRequestReceptionBulkoperations) wireRequestReceptionBulkoperations {
	t.Helper()
	select {
	case req := <-recorded:
		return req
	default:
		t.Fatal("expected a request to reach the test server")
		return wireRequestReceptionBulkoperations{}
	}
}

// wireJSONContainsReceptionBulkoperations reports whether got holds every field of want with the same value;
// the client owns the stream flag, so it is not compared.
func wireJSONContainsReceptionBulkoperations(got, want []byte) bool {
	var gotObject, wantObject map[string]any
	if json.Unmarshal(got, &gotObject) != nil || json.Unmarshal(want, &wantObject) != nil {
		return wireJSONBytesEqualReceptionBulkoperations(got, want)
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

// setWireValueReceptionBulkoperations sets a named string, int or float field, or the value a pointer field points to.
func setWireValueReceptionBulkoperations(t *testing.T, target any, value any) {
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

func wireJSONBytesEqualReceptionBulkoperations(got, want []byte) bool {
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
