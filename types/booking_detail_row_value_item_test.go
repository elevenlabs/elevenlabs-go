package types

import (
	"testing"
)

func TestBookingDetailRowValueItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(BookingDetailRowValueItem))
}
