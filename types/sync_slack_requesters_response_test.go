package types

import (
	"testing"
)

func TestSyncSlackRequestersResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "created_count": 123,
  "existing_count": 123,
  "skipped_count": 123
}`
	assertRoundTrip(t, wire, new(SyncSlackRequestersResponse))
}
