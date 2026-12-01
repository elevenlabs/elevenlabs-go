package customersupport

import (
	"testing"
)

func TestSyncSlackRequestersRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "integration_connection_id": "value"
}`
	assertRoundTrip(t, wire, new(SyncSlackRequestersRequest))
}
