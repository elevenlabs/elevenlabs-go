package types

import (
	"testing"
)

func TestGetTicketResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "id": "value",
  "subject": "value",
  "description": "value",
  "status": "open",
  "priority": "low",
  "requester": {
    "id": "value",
    "first_name": "value",
    "last_name": "value",
    "full_name": "value",
    "email": "value"
  },
  "tag_ids": [
    "value"
  ],
  "assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "secondary_assignee": {
    "type": "ai_agent",
    "id": "value",
    "name": "value"
  },
  "subscribers": [
    {
      "type": "human_agent",
      "id": "value",
      "name": "value",
      "email": "value"
    }
  ],
  "sla": {
    "metric": "first_response",
    "duration_secs": 123,
    "started_at_unix_secs": 123,
    "due_at_unix_secs": 123
  },
  "deadline_at_unix_secs": 123,
  "created_at_unix_secs": 123,
  "updated_at_unix_secs": 123,
  "events": [
    {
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
  ]
}`
	assertRoundTrip(t, wire, new(GetTicketResponse))
}
