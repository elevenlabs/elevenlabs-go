package types

import (
	"testing"
)

func TestTicketRequesterResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "id": "value",
  "first_name": "value",
  "last_name": "value",
  "full_name": "value",
  "email": "value"
}`
	assertRoundTrip(t, wire, new(TicketRequesterResponse))
}

func TestTicketRequesterResponseRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "id": "value",
  "first_name": "value",
  "last_name": "value",
  "full_name": "value",
  "email": "value"
}`
	assertRoundTrip(t, wire, new(TicketRequesterResponse))
}
