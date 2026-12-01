package types

import (
	"testing"
)

func TestTicketEventHumanAgentAuthorResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "human_agent",
  "id": "value",
  "name": "value",
  "email": "value"
}`
	assertRoundTrip(t, wire, new(TicketEventHumanAgentAuthorResponse))
}
