package types

import (
	"testing"
)

func TestTicketAssigneeChangedEventResponseBeforeRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "ai_agent",
  "id": "value",
  "name": "value"
}`
	assertRoundTrip(t, wire, new(TicketAssigneeChangedEventResponseBefore))
}
