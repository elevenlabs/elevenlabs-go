package workspaces

import (
	"testing"
)

func TestBodySmbResellerResendWorkspaceInviteRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "email": "value"
}`
	assertRoundTrip(t, wire, new(BodySmbResellerResendWorkspaceInvite))
}

func TestBodySmbResellerRevokeWorkspaceInviteRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "email": "value"
}`
	assertRoundTrip(t, wire, new(BodySmbResellerRevokeWorkspaceInvite))
}
