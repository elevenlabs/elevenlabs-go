package types

import (
	"testing"
)

func TestResellerWorkspaceUsageRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "channels": [
    {
      "channel": "phone",
      "quantity": 9.99
    }
  ],
  "llm_tokens": [
    {
      "charge_type": "llm_input_tokens",
      "model": "gpt-4o-mini",
      "quantity": 9.99
    }
  ],
  "workspace_id": "value",
  "business_name": "value",
  "metadata": {
    "key": "value"
  },
  "phone_numbers": [
    "value"
  ],
  "receptionists": [
    {
      "channels": [
        {
          "channel": "phone",
          "quantity": 9.99
        }
      ],
      "llm_tokens": [
        {
          "charge_type": "llm_input_tokens",
          "model": "gpt-4o-mini",
          "quantity": 9.99
        }
      ],
      "agent_id": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(ResellerWorkspaceUsage))
}
