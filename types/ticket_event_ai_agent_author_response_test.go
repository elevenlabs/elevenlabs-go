package types

import (
	"testing"
)

func TestTicketEventAiAgentAuthorResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "ai_agent",
  "id": "value",
  "name": "value"
}`
	assertRoundTrip(t, wire, new(TicketEventAiAgentAuthorResponse))
}
