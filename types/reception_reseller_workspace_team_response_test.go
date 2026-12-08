package types

import (
	"testing"
)

func TestReceptionResellerWorkspaceTeamResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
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
}`
	assertRoundTrip(t, wire, new(ReceptionResellerWorkspaceTeamResponse))
}
