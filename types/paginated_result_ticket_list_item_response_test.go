package types

import (
	"testing"
)

func TestPaginatedResultTicketListItemResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "results": [
    {
      "id": "value",
      "subject": "value",
      "status": "open",
      "priority": "low",
      "requester": {
        "id": "value",
        "first_name": "value",
        "last_name": "value",
        "full_name": "value",
        "email": "value"
      },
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
      "tag_ids": [
        "value"
      ],
      "sla": {
        "metric": "first_response",
        "duration_secs": 123,
        "started_at_unix_secs": 123,
        "due_at_unix_secs": 123
      },
      "deadline_at_unix_secs": 123,
      "created_at_unix_secs": 123,
      "updated_at_unix_secs": 123
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`
	assertRoundTrip(t, wire, new(PaginatedResultTicketListItemResponse))
}
