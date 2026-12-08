package types

import (
	"testing"
)

func TestCreateTeamInviteRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "email": "value",
  "role": "workspace_admin"
}`
	assertRoundTrip(t, wire, new(CreateTeamInviteRequest))
}

func TestCreateTeamInviteRequestRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "email": "value",
  "role": "workspace_admin"
}`
	assertRoundTrip(t, wire, new(CreateTeamInviteRequest))
}
