package types

import (
	"testing"
)

func TestMarkActivityReadParamsRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "smb_tool_type": "mark_activity_read"
}`
	assertRoundTrip(t, wire, new(MarkActivityReadParams))
}
