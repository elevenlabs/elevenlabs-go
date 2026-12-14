package types

import (
	"testing"
)

func TestResellerWorkspaceSoftDeleteResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "workspace_id": "value",
  "is_deleted": true
}`
	assertRoundTrip(t, wire, new(ResellerWorkspaceSoftDeleteResponse))
}
