package types

import (
	"testing"
)

func TestTicketListItemResponseAssigneeRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "ai_agent",
  "id": "value",
  "name": "value"
}`
	assertRoundTrip(t, wire, new(TicketListItemResponseAssignee))
}
