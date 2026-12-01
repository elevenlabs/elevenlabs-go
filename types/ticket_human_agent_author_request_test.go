package types

import (
	"testing"
)

func TestTicketHumanAgentAuthorRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "human_agent"
}`
	assertRoundTrip(t, wire, new(TicketHumanAgentAuthorRequest))
}
