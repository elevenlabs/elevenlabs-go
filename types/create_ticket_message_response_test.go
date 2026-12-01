package types

import (
	"testing"
)

func TestCreateTicketMessageResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "ticket_id": "value",
  "event": {
    "id": "value",
    "visibility": "public",
    "author": {
      "id": "value",
      "first_name": "value",
      "last_name": "value",
      "full_name": "value",
      "email": "value",
      "type": "requester"
    },
    "created_at_unix_secs": 123,
    "type": "message",
    "body": "value"
  }
}`
	assertRoundTrip(t, wire, new(CreateTicketMessageResponse))
}
