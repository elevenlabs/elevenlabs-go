package types

import (
	"testing"
)

func TestTicketTagResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "id": "value",
  "name": "value",
  "archived": true
}`
	assertRoundTrip(t, wire, new(TicketTagResponse))
}
