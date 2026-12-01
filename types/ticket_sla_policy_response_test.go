package types

import (
	"testing"
)

func TestTicketSlaPolicyResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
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
}`
	assertRoundTrip(t, wire, new(TicketSlaPolicyResponse))
}
