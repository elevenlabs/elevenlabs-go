package types

import (
	"testing"
)

func TestTicketSlaSummaryResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "metric": "first_response",
  "duration_secs": 123,
  "started_at_unix_secs": 123,
  "due_at_unix_secs": 123
}`
	assertRoundTrip(t, wire, new(TicketSlaSummaryResponse))
}
