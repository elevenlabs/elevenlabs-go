package types

import (
	"testing"
)

func TestBookingDetailRowRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "label": [
    {
      "type": "text",
      "value": "value"
    }
  ],
  "value": [
    {
      "type": "text",
      "value": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(BookingDetailRow))
}
