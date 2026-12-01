package types

import (
	"testing"
)

func TestTicketRequesterAuthorRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "requester"
}`
	assertRoundTrip(t, wire, new(TicketRequesterAuthorRequest))
}
