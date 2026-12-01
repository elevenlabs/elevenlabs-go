package customersupport

import (
	"testing"
)

func TestCreateTicketSlaPolicyRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "name": "value",
  "description": "value",
  "targets": [
    {
      "metric": "first_response",
      "priority": "low",
      "duration_secs": 123
    }
  ]
}`
	assertRoundTrip(t, wire, new(CreateTicketSlaPolicyRequest))
}

func TestUpdateTicketSlaPolicyRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "name": "value",
  "description": "value",
  "targets": [
    {
      "metric": "first_response",
      "priority": "low",
      "duration_secs": 123
    }
  ],
  "archived": true
}`
	assertRoundTrip(t, wire, new(UpdateTicketSlaPolicyRequest))
}
