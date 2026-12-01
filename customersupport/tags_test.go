package customersupport

import (
	"testing"
)

func TestCreateTicketTagRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "name": "value"
}`
	assertRoundTrip(t, wire, new(CreateTicketTagRequest))
}

func TestUpdateTicketTagRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "name": "value",
  "archived": true
}`
	assertRoundTrip(t, wire, new(UpdateTicketTagRequest))
}
