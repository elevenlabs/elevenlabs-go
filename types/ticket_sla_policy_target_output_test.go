package types

import (
	"testing"
)

func TestTicketSlaPolicyTargetOutputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "metric": "first_response",
  "priority": "low",
  "duration_secs": 123
}`
	assertRoundTrip(t, wire, new(TicketSlaPolicyTargetOutput))
}
