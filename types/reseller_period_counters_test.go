package types

import (
	"testing"
)

func TestResellerPeriodCountersRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "credits_used": 9.99,
  "overage_credits": 9.99,
  "channel_pools": [
    {
      "channels": [
        "phone"
      ],
      "units_used": 9.99
    }
  ]
}`
	assertRoundTrip(t, wire, new(ResellerPeriodCounters))
}
