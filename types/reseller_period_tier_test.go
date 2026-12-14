package types

import (
	"testing"
)

func TestResellerPeriodTierRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "tier_id": "value",
  "tier_name": "value",
  "credits": 9.99,
  "channel_pools": [
    {
      "channels": [
        "phone"
      ],
      "included_units": 9.99
    }
  ]
}`
	assertRoundTrip(t, wire, new(ResellerPeriodTier))
}
