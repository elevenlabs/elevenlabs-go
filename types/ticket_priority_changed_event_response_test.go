package types

import (
	"testing"
)

func TestTicketPriorityChangedEventResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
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
  "type": "priority_changed",
  "before": "low",
  "after": "low"
}`
	assertRoundTrip(t, wire, new(TicketPriorityChangedEventResponse))
}
