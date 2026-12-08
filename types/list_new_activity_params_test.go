package types

import (
	"testing"
)

func TestListNewActivityParamsRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "smb_tool_type": "list_new_activity"
}`
	assertRoundTrip(t, wire, new(ListNewActivityParams))
}
