package types

import (
	"testing"
)

func TestUpdateWorkspaceGroupUsageLimitResponseModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "status": "value"
}`
	assertRoundTrip(t, wire, new(UpdateWorkspaceGroupUsageLimitResponseModel))
}
