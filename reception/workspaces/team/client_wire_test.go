package team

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
	types "github.com/elevenlabs/elevenlabs-go/types"
)

func TestGetWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireReceptionWorkspacesTeam(t, 200, `{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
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
	if !wireJSONBytesEqualReceptionWorkspacesTeam(gotResponse, []byte(`{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)
	}

	req := receiveWireReceptionWorkspacesTeam(t, recorded)
	if req.Method != "GET" {
		t.Fatalf("method: got %q want %q", req.Method, "GET")
	}
	if req.Path != "/v1/reception/reseller/workspaces/value/team" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/workspaces/value/team")
	}
}

func TestGetWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionWorkspacesTeam(t, 422, `{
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

func TestInviteWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireReceptionWorkspacesTeam(t, 200, `{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	var request types.CreateTeamInviteRequest
	if err := json.Unmarshal([]byte(`{
  "workspace_id": "value",
  "email": "value",
  "role": "workspace_admin"
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	result, err := client.Invite(context.Background(), string("value"), &request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionWorkspacesTeam(gotResponse, []byte(`{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)
	}

	req := receiveWireReceptionWorkspacesTeam(t, recorded)
	if req.Method != "POST" {
		t.Fatalf("method: got %q want %q", req.Method, "POST")
	}
	if req.Path != "/v1/reception/reseller/workspaces/value/team/invites" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/workspaces/value/team/invites")
	}
	wantBody, err := json.Marshal(&request)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	if !wireJSONContainsReceptionWorkspacesTeam(req.Body, wantBody) {
		t.Fatalf("request body mismatch\n got: %s\nwant: %s", string(req.Body), string(wantBody))
	}
}

func TestInviteWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionWorkspacesTeam(t, 422, `{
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

	var request types.CreateTeamInviteRequest
	if err := json.Unmarshal([]byte(`{
  "workspace_id": "value",
  "email": "value",
  "role": "workspace_admin"
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	_, err := client.Invite(context.Background(), string("value"), &request)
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

func TestResendInviteWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireReceptionWorkspacesTeam(t, 200, `{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	var request workspaces.BodySmbResellerResendWorkspaceInvite
	if err := json.Unmarshal([]byte(`{
  "workspace_id": "value",
  "email": "value"
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	result, err := client.ResendInvite(context.Background(), string("value"), &request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionWorkspacesTeam(gotResponse, []byte(`{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)
	}

	req := receiveWireReceptionWorkspacesTeam(t, recorded)
	if req.Method != "POST" {
		t.Fatalf("method: got %q want %q", req.Method, "POST")
	}
	if req.Path != "/v1/reception/reseller/workspaces/value/team/invites/resend" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/workspaces/value/team/invites/resend")
	}
	wantBody, err := json.Marshal(&request)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	if !wireJSONContainsReceptionWorkspacesTeam(req.Body, wantBody) {
		t.Fatalf("request body mismatch\n got: %s\nwant: %s", string(req.Body), string(wantBody))
	}
}

func TestResendInviteWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionWorkspacesTeam(t, 422, `{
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

	var request workspaces.BodySmbResellerResendWorkspaceInvite
	if err := json.Unmarshal([]byte(`{
  "workspace_id": "value",
  "email": "value"
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	_, err := client.ResendInvite(context.Background(), string("value"), &request)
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

func TestRevokeInviteWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireReceptionWorkspacesTeam(t, 200, `{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	var request workspaces.BodySmbResellerRevokeWorkspaceInvite
	if err := json.Unmarshal([]byte(`{
  "workspace_id": "value",
  "email": "value"
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	result, err := client.RevokeInvite(context.Background(), string("value"), &request)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionWorkspacesTeam(gotResponse, []byte(`{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)
	}

	req := receiveWireReceptionWorkspacesTeam(t, recorded)
	if req.Method != "POST" {
		t.Fatalf("method: got %q want %q", req.Method, "POST")
	}
	if req.Path != "/v1/reception/reseller/workspaces/value/team/invites/revoke" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/workspaces/value/team/invites/revoke")
	}
	wantBody, err := json.Marshal(&request)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	if !wireJSONContainsReceptionWorkspacesTeam(req.Body, wantBody) {
		t.Fatalf("request body mismatch\n got: %s\nwant: %s", string(req.Body), string(wantBody))
	}
}

func TestRevokeInviteWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionWorkspacesTeam(t, 422, `{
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

	var request workspaces.BodySmbResellerRevokeWorkspaceInvite
	if err := json.Unmarshal([]byte(`{
  "workspace_id": "value",
  "email": "value"
}`), &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	_, err := client.RevokeInvite(context.Background(), string("value"), &request)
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

func TestRemoveMemberWire(t *testing.T) {
	t.Parallel()

	server, recorded := serveWireReceptionWorkspacesTeam(t, 200, `{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)

	client := NewClient(core.NewRequestOptions(
		option.WithBaseURL(server.URL),
	))

	result, err := client.RemoveMember(context.Background(), string("value"), string("value2"))
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	gotResponse, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if !wireJSONBytesEqualReceptionWorkspacesTeam(gotResponse, []byte(`{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)) {
		t.Fatalf("response mismatch\n got: %s\nwant: %s", string(gotResponse), `{
  "members": [
    {
      "user_id": "value",
      "email": "value",
      "first_name": "value",
      "is_owner": true,
      "is_admin": true,
      "picture_url": "value",
      "is_suspended": true
    }
  ],
  "invites": [
    {
      "email": "value",
      "seat_type": "workspace_admin",
      "inviting_user_email": "value",
      "created_at_unix": 123
    }
  ],
  "max_team_members": 123,
  "seats_used": 123
}`)
	}

	req := receiveWireReceptionWorkspacesTeam(t, recorded)
	if req.Method != "DELETE" {
		t.Fatalf("method: got %q want %q", req.Method, "DELETE")
	}
	if req.Path != "/v1/reception/reseller/workspaces/value/team/members/value2" {
		t.Fatalf("path: got %q want %q", req.Path, "/v1/reception/reseller/workspaces/value/team/members/value2")
	}
}

func TestRemoveMemberWireError422(t *testing.T) {
	t.Parallel()

	server, _ := serveWireReceptionWorkspacesTeam(t, 422, `{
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

	_, err := client.RemoveMember(context.Background(), string("value"), string("value2"))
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

type wireRequestReceptionWorkspacesTeam struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   []byte
}

// serveWireReceptionWorkspacesTeam records the request inside the handler, where the body is still readable,
// and answers with the given status and JSON body.
func serveWireReceptionWorkspacesTeam(t *testing.T, status int, responseBody string) (*httptest.Server, <-chan wireRequestReceptionWorkspacesTeam) {
	t.Helper()
	recorded := make(chan wireRequestReceptionWorkspacesTeam, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case recorded <- wireRequestReceptionWorkspacesTeam{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header.Clone(), Body: body}:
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

func receiveWireReceptionWorkspacesTeam(t *testing.T, recorded <-chan wireRequestReceptionWorkspacesTeam) wireRequestReceptionWorkspacesTeam {
	t.Helper()
	select {
	case req := <-recorded:
		return req
	default:
		t.Fatal("expected a request to reach the test server")
		return wireRequestReceptionWorkspacesTeam{}
	}
}

// wireJSONContainsReceptionWorkspacesTeam reports whether got holds every field of want with the same value;
// the client owns the stream flag, so it is not compared.
func wireJSONContainsReceptionWorkspacesTeam(got, want []byte) bool {
	var gotObject, wantObject map[string]any
	if json.Unmarshal(got, &gotObject) != nil || json.Unmarshal(want, &wantObject) != nil {
		return wireJSONBytesEqualReceptionWorkspacesTeam(got, want)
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

// setWireValueReceptionWorkspacesTeam sets a named string, int or float field, or the value a pointer field points to.
func setWireValueReceptionWorkspacesTeam(t *testing.T, target any, value any) {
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

func wireJSONBytesEqualReceptionWorkspacesTeam(got, want []byte) bool {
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
