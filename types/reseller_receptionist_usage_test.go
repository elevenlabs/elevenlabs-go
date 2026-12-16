package types

import (
	"testing"
)

func TestResellerReceptionistUsageRoundTrip(t *testing.T) {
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
  "agent_id": "value"
}`
	assertRoundTrip(t, wire, new(ResellerReceptionistUsage))
}
