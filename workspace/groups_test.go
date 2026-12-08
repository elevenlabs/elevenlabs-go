package workspace

import (
	"testing"
)

func TestUpdateWorkspaceGroupUsageLimitRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "usage_limit": 123
}`
	assertRoundTrip(t, wire, new(UpdateWorkspaceGroupUsageLimitRequestModel))
}
