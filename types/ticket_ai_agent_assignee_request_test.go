package types

import (
	"testing"
)

func TestTicketAiAgentAssigneeRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "ai_agent",
  "id": "value"
}`
	assertRoundTrip(t, wire, new(TicketAiAgentAssigneeRequest))
}
