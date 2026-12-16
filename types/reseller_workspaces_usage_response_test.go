package types

import (
	"testing"
)

func TestResellerWorkspacesUsageResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "start_unix": 123,
  "end_unix": 123,
  "workspaces": [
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
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`
	assertRoundTrip(t, wire, new(ResellerWorkspacesUsageResponse))
}
