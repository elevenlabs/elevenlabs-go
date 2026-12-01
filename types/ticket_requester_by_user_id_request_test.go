package types

import (
	"testing"
)

func TestTicketRequesterByUserIdRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "user_id",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(TicketRequesterByUserIdRequest))
}
