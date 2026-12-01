package types

import (
	"testing"
)

func TestPaginatedResultTicketSlaPolicyResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "results": [
    {
      "id": "value",
      "name": "value",
      "description": "value",
      "targets": [
        {
          "metric": "first_response",
          "priority": "low",
          "duration_secs": 123
        }
      ],
      "archived": true,
      "created_at_unix_secs": 123,
      "updated_at_unix_secs": 123
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`
	assertRoundTrip(t, wire, new(PaginatedResultTicketSlaPolicyResponse))
}
