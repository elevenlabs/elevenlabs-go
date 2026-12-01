package types

import (
	"testing"
)

func TestGetTicketResponseSecondaryAssigneeRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "ai_agent",
  "id": "value",
  "name": "value"
}`
	assertRoundTrip(t, wire, new(GetTicketResponseSecondaryAssignee))
}
