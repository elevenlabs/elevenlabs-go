package types

import (
	"testing"
)

func TestTicketRequesterByEmailRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "email",
  "value": "value",
  "full_name": "value"
}`
	assertRoundTrip(t, wire, new(TicketRequesterByEmailRequest))
}
