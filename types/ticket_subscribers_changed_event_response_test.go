package types

import (
	"testing"
)

func TestTicketSubscribersChangedEventResponseRoundTrip(t *testing.T) {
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
  "type": "subscribers_changed",
  "before": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "after": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(TicketSubscribersChangedEventResponse))
}
