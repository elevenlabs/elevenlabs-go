package types

import (
	"testing"
)

func TestBookingDetailRowLabelItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(BookingDetailRowLabelItem))
}
