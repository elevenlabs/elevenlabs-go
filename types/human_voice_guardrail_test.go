package types

import (
	"testing"
)

func TestHumanVoiceGuardrailRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "is_enabled": true
}`
	assertRoundTrip(t, wire, new(HumanVoiceGuardrail))
}
