package types

import (
	"testing"
)

func TestTicketRequesterBySlackRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "slack",
  "team_id": "value",
  "user_id": "value",
  "full_name": "value"
}`
	assertRoundTrip(t, wire, new(TicketRequesterBySlackRequest))
}
