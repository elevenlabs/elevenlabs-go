package types

import (
	"testing"
)

func TestReceptionResellerWorkspacesBillingPeriodsResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "workspaces": [
    {
      "workspace_id": "value",
      "business_name": "value",
      "metadata": {
        "key": "value"
      },
      "periods": [
        {
          "billing_cycle_id": "value",
          "billing_period": "monthly_period",
          "start_unix": 123,
          "end_unix": 123,
          "closed_by": "new_subscription",
          "tier": {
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
          },
          "counters": {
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
          }
        }
      ]
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`
	assertRoundTrip(t, wire, new(ReceptionResellerWorkspacesBillingPeriodsResponse))
}
