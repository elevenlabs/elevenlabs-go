package types

import (
	"testing"
)

func TestTicketSecondaryAssigneeChangedEventResponseRoundTrip(t *testing.T) {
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
  "type": "secondary_assignee_changed",
  "before": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "after": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  }
}`
	assertRoundTrip(t, wire, new(TicketSecondaryAssigneeChangedEventResponse))
}
