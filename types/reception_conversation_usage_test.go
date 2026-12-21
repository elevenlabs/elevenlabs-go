package types

import (
	"testing"
)

func TestReceptionConversationUsageRoundTrip(t *testing.T) {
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
  "state": "within_allowance"
}`
	assertRoundTrip(t, wire, new(ReceptionConversationUsage))
}
