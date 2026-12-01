package tickets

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
	customersupport "github.com/elevenlabs/elevenlabs-go/customersupport"
	option "github.com/elevenlabs/elevenlabs-go/option"
)

func TestListWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireCustomersupportTickets(t, 200, `{
  "results": [
    {
      "id": "value",
      "subject": "value",
      "status": "open",
      "priority": "low",
      "requester": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value"
      },
      "assignee": {
        "type": "ai_agent",
        "id": "value",
        "name": "value"
      },
      "secondary_assignee": {
        "type": "ai_agent",
        "id": "value",
        "name": "value"
      },
      "subscribers": [
        {
          "type": "human_agent",
          "id": "value",
          "name": "value",
          "email": "value"
        }
      ],
      "tag_ids": [
        "value"
      ],
      "sla": {
        "metric": "first_response",
        "duration_secs": 123,
        "started_at_unix_secs": 123,
        "due_at_unix_secs": 123
      },
      "deadline_at_unix_secs": 123,
      "created_at_unix_secs": 123,
      "updated_at_unix_secs": 123
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	pageSizeValue := int(100)
	cursorValue := string("value")
	searchValue := string("value")
	unassignedValue := bool(true)
	request := &customersupport.ListTicketsRequest{
		PageSize:   &pageSizeValue,
		Cursor:     &cursorValue,
		Search:     &searchValue,
		Unassigned: &unassignedValue,
	}
	result, err := client.List(context.Background(), request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualCustomersupportTickets(gotResponse, []byte(`{
  "results": [
    {
      "id": "value",
      "subject": "value",
      "status": "open",
      "priority": "low",
      "requester": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value"
      },
      "assignee": {
        "type": "ai_agent",
        "id": "value",
        "name": "value"
      },
      "secondary_assignee": {
        "type": "ai_agent",
        "id": "value",
        "name": "value"
      },
      "subscribers": [
        {
          "type": "human_agent",
          "id": "value",
          "name": "value",
          "email": "value"
        }
      ],
      "tag_ids": [
        "value"
      ],
      "sla": {
        "metric": "first_response",
        "duration_secs": 123,
        "started_at_unix_secs": 123,
        "due_at_unix_secs": 123
      },
      "deadline_at_unix_secs": 123,
      "created_at_unix_secs": 123,
      "updated_at_unix_secs": 123
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "results": [
    {
      "id": "value",
      "subject": "value",
      "status": "open",
      "priority": "low",
      "requester": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value"
      },
      "assignee": {
        "type": "ai_agent",
        "id": "value",
        "name": "value"
      },
      "secondary_assignee": {
        "type": "ai_agent",
        "id": "value",
        "name": "value"
      },
      "subscribers": [
        {
          "type": "human_agent",
          "id": "value",
          "name": "value",
          "email": "value"
        }
      ],
      "tag_ids": [
        "value"
      ],
      "sla": {
        "metric": "first_response",
        "duration_secs": 123,
        "started_at_unix_secs": 123,
        "due_at_unix_secs": 123
      },
      "deadline_at_unix_secs": 123,
      "created_at_unix_secs": 123,
      "updated_at_unix_secs": 123
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`)
	}

	req := receiveWireCustomersupportTickets(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/support/tickets" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/support/tickets")
	}
	if got := req.Query.Get("page_size"); got != "100" {
		t.Fatalf("query %s: got %q want %q", "page_size", got, "100")
	}
	if got := req.Query.Get("cursor"); got != "value" {
		t.Fatalf("query %s: got %q want %q", "cursor", got, "value")
	}
	if got := req.Query.Get("search"); got != "value" {
		t.Fatalf("query %s: got %q want %q", "search", got, "value")
	}
	if got := req.Query.Get("unassigned"); got != "true" {
		t.Fatalf("query %s: got %q want %q", "unassigned", got, "true")
	}
}

func TestListWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireCustomersupportTickets(t, 422, `{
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

	pageSizeValue := int(100)
	cursorValue := string("value")
	searchValue := string("value")
	unassignedValue := bool(true)
	request := &customersupport.ListTicketsRequest{
		PageSize:   &pageSizeValue,
		Cursor:     &cursorValue,
		Search:     &searchValue,
		Unassigned: &unassignedValue,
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

	server, recorded := serveWireCustomersupportTickets(t, 201, `{
  "id": "value",
  "subject": "value",
  "description": "value",
  "status": "open",
  "priority": "low",
  "requester": {
    "id": "value",
    "first_name": "value",
    "last_name": "value",
    "full_name": "value",
    "email": "value"
  },
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "sla": {
    "metric": "first_response",
    "duration_secs": 123,
    "started_at_unix_secs": 123,
    "due_at_unix_secs": 123
  },
  "deadline_at_unix_secs": 123,
  "created_at_unix_secs": 123,
  "updated_at_unix_secs": 123,
  "events": [
    {
      "id": "value",
      "visibility": "public",
      "author": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value",
        "type": "requester"
      },
      "created_at_unix_secs": 123,
      "type": "message",
      "body": "value"
    }
  ]
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	var request customersupport.CreateTicketRequest
	if err := json.Unmarshal([]byte(`{
  "requester": {
    "type": "user_id",
    "value": "value"
  },
  "author": {
    "type": "requester"
  },
  "subject": "value",
  "description": "value",
  "priority": "low",
  "deadline_at_unix_secs": 123,
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value"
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
	if !wireJSONBytesEqualCustomersupportTickets(gotResponse, []byte(`{
  "id": "value",
  "subject": "value",
  "description": "value",
  "status": "open",
  "priority": "low",
  "requester": {
    "id": "value",
    "first_name": "value",
    "last_name": "value",
    "full_name": "value",
    "email": "value"
  },
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "sla": {
    "metric": "first_response",
    "duration_secs": 123,
    "started_at_unix_secs": 123,
    "due_at_unix_secs": 123
  },
  "deadline_at_unix_secs": 123,
  "created_at_unix_secs": 123,
  "updated_at_unix_secs": 123,
  "events": [
    {
      "id": "value",
      "visibility": "public",
      "author": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value",
        "type": "requester"
      },
      "created_at_unix_secs": 123,
      "type": "message",
      "body": "value"
    }
  ]
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "id": "value",
  "subject": "value",
  "description": "value",
  "status": "open",
  "priority": "low",
  "requester": {
    "id": "value",
    "first_name": "value",
    "last_name": "value",
    "full_name": "value",
    "email": "value"
  },
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "sla": {
    "metric": "first_response",
    "duration_secs": 123,
    "started_at_unix_secs": 123,
    "due_at_unix_secs": 123
  },
  "deadline_at_unix_secs": 123,
  "created_at_unix_secs": 123,
  "updated_at_unix_secs": 123,
  "events": [
    {
      "id": "value",
      "visibility": "public",
      "author": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value",
        "type": "requester"
      },
      "created_at_unix_secs": 123,
      "type": "message",
      "body": "value"
    }
  ]
}`)
	}

	req := receiveWireCustomersupportTickets(t, recorded)
	if req.Method != "POST" {
		t.Fatalf("method: got %q want %q", req.Method, "POST")
	}
	if req.Path != "/v1/support/tickets" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/support/tickets")
	}
	wantBody, err := json.Marshal(&request)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	if !wireJSONContainsCustomersupportTickets(req.Body, wantBody) {
		t.Fatalf("request body mismatch\n got: %s\nwant: %s", string(req.Body), string(wantBody))
	}
}

func TestCreateWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireCustomersupportTickets(t, 422, `{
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

	var request customersupport.CreateTicketRequest
	if err := json.Unmarshal([]byte(`{
  "requester": {
    "type": "user_id",
    "value": "value"
  },
  "author": {
    "type": "requester"
  },
  "subject": "value",
  "description": "value",
  "priority": "low",
  "deadline_at_unix_secs": 123,
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value"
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

func TestCreateMessageWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireCustomersupportTickets(t, 201, `{
  "ticket_id": "value",
  "event": {
    "id": "value",
    "visibility": "public",
    "author": {
      "id": "value",
      "first_name": "value",
      "last_name": "value",
      "full_name": "value",
      "email": "value",
      "type": "requester"
    },
    "created_at_unix_secs": 123,
    "type": "message",
    "body": "value"
  }
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	var request customersupport.CreateTicketMessageRequest
	if err := json.Unmarshal([]byte(`{
  "ticket_id": "value",
  "author": {
    "type": "requester"
  },
  "body": "value",
  "visibility": "public",
  "status": "open"
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	result, err := client.CreateMessage(context.Background(), string("value"), &request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualCustomersupportTickets(gotResponse, []byte(`{
  "ticket_id": "value",
  "event": {
    "id": "value",
    "visibility": "public",
    "author": {
      "id": "value",
      "first_name": "value",
      "last_name": "value",
      "full_name": "value",
      "email": "value",
      "type": "requester"
    },
    "created_at_unix_secs": 123,
    "type": "message",
    "body": "value"
  }
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "ticket_id": "value",
  "event": {
    "id": "value",
    "visibility": "public",
    "author": {
      "id": "value",
      "first_name": "value",
      "last_name": "value",
      "full_name": "value",
      "email": "value",
      "type": "requester"
    },
    "created_at_unix_secs": 123,
    "type": "message",
    "body": "value"
  }
}`)
	}

	req := receiveWireCustomersupportTickets(t, recorded)
	if req.Method != "POST" {
		t.Fatalf("method: got %q want %q", req.Method, "POST")
	}
	if req.Path != "/v1/support/tickets/value/messages" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/support/tickets/value/messages")
	}
	wantBody, err := json.Marshal(&request)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	if !wireJSONContainsCustomersupportTickets(req.Body, wantBody) {
		t.Fatalf("request body mismatch\n got: %s\nwant: %s", string(req.Body), string(wantBody))
	}
}

func TestCreateMessageWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireCustomersupportTickets(t, 422, `{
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

	var request customersupport.CreateTicketMessageRequest
	if err := json.Unmarshal([]byte(`{
  "ticket_id": "value",
  "author": {
    "type": "requester"
  },
  "body": "value",
  "visibility": "public",
  "status": "open"
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	_, err := client.CreateMessage(context.Background(), string("value"), &request)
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

	server, recorded := serveWireCustomersupportTickets(t, 200, `{
  "id": "value",
  "subject": "value",
  "description": "value",
  "status": "open",
  "priority": "low",
  "requester": {
    "id": "value",
    "first_name": "value",
    "last_name": "value",
    "full_name": "value",
    "email": "value"
  },
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "sla": {
    "metric": "first_response",
    "duration_secs": 123,
    "started_at_unix_secs": 123,
    "due_at_unix_secs": 123
  },
  "deadline_at_unix_secs": 123,
  "created_at_unix_secs": 123,
  "updated_at_unix_secs": 123,
  "events": [
    {
      "id": "value",
      "visibility": "public",
      "author": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value",
        "type": "requester"
      },
      "created_at_unix_secs": 123,
      "type": "message",
      "body": "value"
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
	if !wireJSONBytesEqualCustomersupportTickets(gotResponse, []byte(`{
  "id": "value",
  "subject": "value",
  "description": "value",
  "status": "open",
  "priority": "low",
  "requester": {
    "id": "value",
    "first_name": "value",
    "last_name": "value",
    "full_name": "value",
    "email": "value"
  },
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "sla": {
    "metric": "first_response",
    "duration_secs": 123,
    "started_at_unix_secs": 123,
    "due_at_unix_secs": 123
  },
  "deadline_at_unix_secs": 123,
  "created_at_unix_secs": 123,
  "updated_at_unix_secs": 123,
  "events": [
    {
      "id": "value",
      "visibility": "public",
      "author": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value",
        "type": "requester"
      },
      "created_at_unix_secs": 123,
      "type": "message",
      "body": "value"
    }
  ]
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "id": "value",
  "subject": "value",
  "description": "value",
  "status": "open",
  "priority": "low",
  "requester": {
    "id": "value",
    "first_name": "value",
    "last_name": "value",
    "full_name": "value",
    "email": "value"
  },
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "sla": {
    "metric": "first_response",
    "duration_secs": 123,
    "started_at_unix_secs": 123,
    "due_at_unix_secs": 123
  },
  "deadline_at_unix_secs": 123,
  "created_at_unix_secs": 123,
  "updated_at_unix_secs": 123,
  "events": [
    {
      "id": "value",
      "visibility": "public",
      "author": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value",
        "type": "requester"
      },
      "created_at_unix_secs": 123,
      "type": "message",
      "body": "value"
    }
  ]
}`)
	}

	req := receiveWireCustomersupportTickets(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/support/tickets/value" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/support/tickets/value")
	}
}

func TestGetWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireCustomersupportTickets(t, 422, `{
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

func TestUpdateWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireCustomersupportTickets(t, 200, `{
  "id": "value",
  "subject": "value",
  "description": "value",
  "status": "open",
  "priority": "low",
  "requester": {
    "id": "value",
    "first_name": "value",
    "last_name": "value",
    "full_name": "value",
    "email": "value"
  },
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "sla": {
    "metric": "first_response",
    "duration_secs": 123,
    "started_at_unix_secs": 123,
    "due_at_unix_secs": 123
  },
  "deadline_at_unix_secs": 123,
  "created_at_unix_secs": 123,
  "updated_at_unix_secs": 123,
  "events": [
    {
      "id": "value",
      "visibility": "public",
      "author": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value",
        "type": "requester"
      },
      "created_at_unix_secs": 123,
      "type": "message",
      "body": "value"
    }
  ]
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	var request customersupport.UpdateTicketRequest
	if err := json.Unmarshal([]byte(`{
  "ticket_id": "value",
  "subject": "value",
  "status": "open",
  "priority": "low",
  "deadline_at_unix_secs": 123,
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value"
    }
  ]
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	result, err := client.Update(context.Background(), string("value"), &request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualCustomersupportTickets(gotResponse, []byte(`{
  "id": "value",
  "subject": "value",
  "description": "value",
  "status": "open",
  "priority": "low",
  "requester": {
    "id": "value",
    "first_name": "value",
    "last_name": "value",
    "full_name": "value",
    "email": "value"
  },
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "sla": {
    "metric": "first_response",
    "duration_secs": 123,
    "started_at_unix_secs": 123,
    "due_at_unix_secs": 123
  },
  "deadline_at_unix_secs": 123,
  "created_at_unix_secs": 123,
  "updated_at_unix_secs": 123,
  "events": [
    {
      "id": "value",
      "visibility": "public",
      "author": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value",
        "type": "requester"
      },
      "created_at_unix_secs": 123,
      "type": "message",
      "body": "value"
    }
  ]
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "id": "value",
  "subject": "value",
  "description": "value",
  "status": "open",
  "priority": "low",
  "requester": {
    "id": "value",
    "first_name": "value",
    "last_name": "value",
    "full_name": "value",
    "email": "value"
  },
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "sla": {
    "metric": "first_response",
    "duration_secs": 123,
    "started_at_unix_secs": 123,
    "due_at_unix_secs": 123
  },
  "deadline_at_unix_secs": 123,
  "created_at_unix_secs": 123,
  "updated_at_unix_secs": 123,
  "events": [
    {
      "id": "value",
      "visibility": "public",
      "author": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value",
        "type": "requester"
      },
      "created_at_unix_secs": 123,
      "type": "message",
      "body": "value"
    }
  ]
}`)
	}

	req := receiveWireCustomersupportTickets(t, recorded)
	if req.Method != "PATCH" {
		t.Fatalf("method: got %q want %q", req.Method, "PATCH")
	}
	if req.Path != "/v1/support/tickets/value" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/support/tickets/value")
	}
	wantBody, err := json.Marshal(&request)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	if !wireJSONContainsCustomersupportTickets(req.Body, wantBody) {
		t.Fatalf("request body mismatch\n got: %s\nwant: %s", string(req.Body), string(wantBody))
	}
}

func TestUpdateWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireCustomersupportTickets(t, 422, `{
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

	var request customersupport.UpdateTicketRequest
	if err := json.Unmarshal([]byte(`{
  "ticket_id": "value",
  "subject": "value",
  "status": "open",
  "priority": "low",
  "deadline_at_unix_secs": 123,
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value"
    }
  ]
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	_, err := client.Update(context.Background(), string("value"), &request)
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

func TestDeleteWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireCustomersupportTickets(t, 204, "")

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	err := client.Delete(context.Background(), string("value"))
	if err != nil {
		t.Fatalf("call: %v", err)
	}

	req := receiveWireCustomersupportTickets(t, recorded)
	if req.Method != "DELETE" {
		t.Fatalf("method: got %q want %q", req.Method, "DELETE")
	}
	if req.Path != "/v1/support/tickets/value" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/support/tickets/value")
	}
}

func TestDeleteWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireCustomersupportTickets(t, 422, `{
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

	err := client.Delete(context.Background(), string("value"))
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

type wireRequestCustomersupportTickets struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   []byte
}

// serveWireCustomersupportTickets records the request inside the handler, where the body is still readable,
// and answers with the given status and JSON body.
func serveWireCustomersupportTickets(t *testing.T, status int, responseBody string) (*httptest.Server, <-chan wireRequestCustomersupportTickets) {
	t.Helper()
	recorded := make(chan wireRequestCustomersupportTickets, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case recorded <- wireRequestCustomersupportTickets{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header.Clone(), Body: body}:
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

func receiveWireCustomersupportTickets(t *testing.T, recorded <-chan wireRequestCustomersupportTickets) wireRequestCustomersupportTickets {
	t.Helper()
	select {
	case req := <-recorded:
		return req
	default:
		t.Fatal("expected a request to reach the test server")
		return wireRequestCustomersupportTickets{}
	}
}

// wireJSONContainsCustomersupportTickets reports whether got holds every field of want with the same value;
// the client owns the stream flag, so it is not compared.
func wireJSONContainsCustomersupportTickets(got, want []byte) bool {
	var gotObject, wantObject map[string]any
	if json.Unmarshal(got, &gotObject) != nil || json.Unmarshal(want, &wantObject) != nil {
		return wireJSONBytesEqualCustomersupportTickets(got, want)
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

// setWireValueCustomersupportTickets sets a named string, int or float field, or the value a pointer field points to.
func setWireValueCustomersupportTickets(t *testing.T, target any, value any) {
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

func wireJSONBytesEqualCustomersupportTickets(got, want []byte) bool {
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
