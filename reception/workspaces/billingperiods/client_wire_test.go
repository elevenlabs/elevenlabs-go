package billingperiods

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

	server, recorded := serveWireReceptionWorkspacesBillingperiods(t, 200, `{
  "workspaces": [
    {
      "workspace_id": "value",
      "business_name": "value",
      "metadata": {
        "key": "value"
      },
      "periods": [
        {
          "billing_cycle_id": "value",
          "billing_period": "monthly_period",
          "start_unix": 123,
          "end_unix": 123,
          "closed_by": "new_subscription",
          "tier": {
            "tier_id": "value",
            "tier_name": "value",
            "credits": 9.99,
            "channel_pools": [
              {
                "channels": [
                  "phone"
                ],
                "included_units": 9.99
              }
            ]
          },
          "counters": {
            "credits_used": 9.99,
            "overage_credits": 9.99,
            "channel_pools": [
              {
                "channels": [
                  "phone"
                ],
                "units_used": 9.99
              }
            ]
          }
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

	periodsValue := int(12)
	endedAfterUnixValue := int(123)
	cursorValue := string("value")
	pageSizeValue := int(100)
	request := &workspaces.ListBillingPeriodsRequest{
		Periods:        &periodsValue,
		EndedAfterUnix: &endedAfterUnixValue,
		Cursor:         &cursorValue,
		PageSize:       &pageSizeValue,
	}
	result, err := client.List(context.Background(), request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionWorkspacesBillingperiods(gotResponse, []byte(`{
  "workspaces": [
    {
      "workspace_id": "value",
      "business_name": "value",
      "metadata": {
        "key": "value"
      },
      "periods": [
        {
          "billing_cycle_id": "value",
          "billing_period": "monthly_period",
          "start_unix": 123,
          "end_unix": 123,
          "closed_by": "new_subscription",
          "tier": {
            "tier_id": "value",
            "tier_name": "value",
            "credits": 9.99,
            "channel_pools": [
              {
                "channels": [
                  "phone"
                ],
                "included_units": 9.99
              }
            ]
          },
          "counters": {
            "credits_used": 9.99,
            "overage_credits": 9.99,
            "channel_pools": [
              {
                "channels": [
                  "phone"
                ],
                "units_used": 9.99
              }
            ]
          }
        }
      ]
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "workspaces": [
    {
      "workspace_id": "value",
      "business_name": "value",
      "metadata": {
        "key": "value"
      },
      "periods": [
        {
          "billing_cycle_id": "value",
          "billing_period": "monthly_period",
          "start_unix": 123,
          "end_unix": 123,
          "closed_by": "new_subscription",
          "tier": {
            "tier_id": "value",
            "tier_name": "value",
            "credits": 9.99,
            "channel_pools": [
              {
                "channels": [
                  "phone"
                ],
                "included_units": 9.99
              }
            ]
          },
          "counters": {
            "credits_used": 9.99,
            "overage_credits": 9.99,
            "channel_pools": [
              {
                "channels": [
                  "phone"
                ],
                "units_used": 9.99
              }
            ]
          }
        }
      ]
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)
	}

	req := receiveWireReceptionWorkspacesBillingperiods(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/reception/reseller/workspaces/billing-periods" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/workspaces/billing-periods")
	}
	if got := req.Query.Get("periods"); got != "12" {
		t.Fatalf("query %s: got %q want %q", "periods", got, "12")
	}
	if got := req.Query.Get("ended_after_unix"); got != "123" {
		t.Fatalf("query %s: got %q want %q", "ended_after_unix", got, "123")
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

	server, _ := serveWireReceptionWorkspacesBillingperiods(t, 422, `{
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

	periodsValue := int(12)
	endedAfterUnixValue := int(123)
	cursorValue := string("value")
	pageSizeValue := int(100)
	request := &workspaces.ListBillingPeriodsRequest{
		Periods:        &periodsValue,
		EndedAfterUnix: &endedAfterUnixValue,
		Cursor:         &cursorValue,
		PageSize:       &pageSizeValue,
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

	server, recorded := serveWireReceptionWorkspacesBillingperiods(t, 200, `{
  "workspace_id": "value",
  "business_name": "value",
  "metadata": {
    "key": "value"
  },
  "periods": [
    {
      "billing_cycle_id": "value",
      "billing_period": "monthly_period",
      "start_unix": 123,
      "end_unix": 123,
      "closed_by": "new_subscription",
      "tier": {
        "tier_id": "value",
        "tier_name": "value",
        "credits": 9.99,
        "channel_pools": [
          {
            "channels": [
              "phone"
            ],
            "included_units": 9.99
          }
        ]
      },
      "counters": {
        "credits_used": 9.99,
        "overage_credits": 9.99,
        "channel_pools": [
          {
            "channels": [
              "phone"
            ],
            "units_used": 9.99
          }
        ]
      }
    }
  ]
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	periodsValue := int(12)
	endedAfterUnixValue := int(123)
	request := &workspaces.GetBillingPeriodsRequest{
		Periods:        &periodsValue,
		EndedAfterUnix: &endedAfterUnixValue,
	}
	result, err := client.Get(context.Background(), string("value"), request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionWorkspacesBillingperiods(gotResponse, []byte(`{
  "workspace_id": "value",
  "business_name": "value",
  "metadata": {
    "key": "value"
  },
  "periods": [
    {
      "billing_cycle_id": "value",
      "billing_period": "monthly_period",
      "start_unix": 123,
      "end_unix": 123,
      "closed_by": "new_subscription",
      "tier": {
        "tier_id": "value",
        "tier_name": "value",
        "credits": 9.99,
        "channel_pools": [
          {
            "channels": [
              "phone"
            ],
            "included_units": 9.99
          }
        ]
      },
      "counters": {
        "credits_used": 9.99,
        "overage_credits": 9.99,
        "channel_pools": [
          {
            "channels": [
              "phone"
            ],
            "units_used": 9.99
          }
        ]
      }
    }
  ]
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "workspace_id": "value",
  "business_name": "value",
  "metadata": {
    "key": "value"
  },
  "periods": [
    {
      "billing_cycle_id": "value",
      "billing_period": "monthly_period",
      "start_unix": 123,
      "end_unix": 123,
      "closed_by": "new_subscription",
      "tier": {
        "tier_id": "value",
        "tier_name": "value",
        "credits": 9.99,
        "channel_pools": [
          {
            "channels": [
              "phone"
            ],
            "included_units": 9.99
          }
        ]
      },
      "counters": {
        "credits_used": 9.99,
        "overage_credits": 9.99,
        "channel_pools": [
          {
            "channels": [
              "phone"
            ],
            "units_used": 9.99
          }
        ]
      }
    }
  ]
}`)
	}

	req := receiveWireReceptionWorkspacesBillingperiods(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/reception/reseller/workspaces/value/billing-periods" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/workspaces/value/billing-periods")
	}
	if got := req.Query.Get("periods"); got != "12" {
		t.Fatalf("query %s: got %q want %q", "periods", got, "12")
	}
	if got := req.Query.Get("ended_after_unix"); got != "123" {
		t.Fatalf("query %s: got %q want %q", "ended_after_unix", got, "123")
	}
}

func TestGetWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionWorkspacesBillingperiods(t, 422, `{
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

	periodsValue := int(12)
	endedAfterUnixValue := int(123)
	request := &workspaces.GetBillingPeriodsRequest{
		Periods:        &periodsValue,
		EndedAfterUnix: &endedAfterUnixValue,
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

type wireRequestReceptionWorkspacesBillingperiods struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   []byte
}

// serveWireReceptionWorkspacesBillingperiods records the request inside the handler, where the body is still readable,
// and answers with the given status and JSON body.
func serveWireReceptionWorkspacesBillingperiods(t *testing.T, status int, responseBody string) (*httptest.Server, <-chan wireRequestReceptionWorkspacesBillingperiods) {
	t.Helper()
	recorded := make(chan wireRequestReceptionWorkspacesBillingperiods, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case recorded <- wireRequestReceptionWorkspacesBillingperiods{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header.Clone(), Body: body}:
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

func receiveWireReceptionWorkspacesBillingperiods(t *testing.T, recorded <-chan wireRequestReceptionWorkspacesBillingperiods) wireRequestReceptionWorkspacesBillingperiods {
	t.Helper()
	select {
	case req := <-recorded:
		return req
	default:
		t.Fatal("expected a request to reach the test server")
		return wireRequestReceptionWorkspacesBillingperiods{}
	}
}

// wireJSONContainsReceptionWorkspacesBillingperiods reports whether got holds every field of want with the same value;
// the client owns the stream flag, so it is not compared.
func wireJSONContainsReceptionWorkspacesBillingperiods(got, want []byte) bool {
	var gotObject, wantObject map[string]any
	if json.Unmarshal(got, &gotObject) != nil || json.Unmarshal(want, &wantObject) != nil {
		return wireJSONBytesEqualReceptionWorkspacesBillingperiods(got, want)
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

// setWireValueReceptionWorkspacesBillingperiods sets a named string, int or float field, or the value a pointer field points to.
func setWireValueReceptionWorkspacesBillingperiods(t *testing.T, target any, value any) {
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

func wireJSONBytesEqualReceptionWorkspacesBillingperiods(got, want []byte) bool {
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
