package types

import (
	"testing"
)

func TestChannelPoolRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "channels": [
    "phone"
  ],
  "included_units": 9.99,
  "overage_price_per_unit_usd": 9.99
}`
	assertRoundTrip(t, wire, new(ChannelPool))
}
