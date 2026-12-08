package team

import (
	"testing"
)

func TestBodySmbCancelTeamInviteRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "email": "value"
}`
	assertRoundTrip(t, wire, new(BodySmbCancelTeamInvite))
}
