package types

import (
	"testing"
)

func TestResellerLlmTokenUsageRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "charge_type": "llm_input_tokens",
  "model": "gpt-4o-mini",
  "quantity": 9.99
}`
	assertRoundTrip(t, wire, new(ResellerLlmTokenUsage))
}

func TestResellerLlmTokenUsageRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "charge_type": "llm_input_tokens",
  "model": "gpt-4o-mini",
  "quantity": 9.99
}`
	assertRoundTrip(t, wire, new(ResellerLlmTokenUsage))
}
