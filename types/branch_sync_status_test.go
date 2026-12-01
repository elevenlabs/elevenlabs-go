package types

import (
	"testing"
)

func TestBranchSyncStatusRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "branch_id": "value",
  "last_attempt": {
    "outcome": "succeeded",
    "attempted_at": 123
  }
}`
	assertRoundTrip(t, wire, new(BranchSyncStatus))
}
