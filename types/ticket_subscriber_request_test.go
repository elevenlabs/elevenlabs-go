package types

import (
	"testing"
)

func TestTicketSubscriberRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "human_agent",
  "id": "value"
}`
	assertRoundTrip(t, wire, new(TicketSubscriberRequest))
}
