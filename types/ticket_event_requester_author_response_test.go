package types

import (
	"testing"
)

func TestTicketEventRequesterAuthorResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "id": "value",
  "first_name": "value",
  "last_name": "value",
  "full_name": "value",
  "email": "value",
  "type": "requester"
}`
	assertRoundTrip(t, wire, new(TicketEventRequesterAuthorResponse))
}
