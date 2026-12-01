package types

import (
	"testing"
)

func TestTicketTagIdsChangedEventResponseRoundTrip(t *testing.T) {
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
  "type": "tag_ids_changed",
  "before": [
    "value"
  ],
  "after": [
    "value"
  ]
}`
	assertRoundTrip(t, wire, new(TicketTagIdsChangedEventResponse))
}
