package types

import (
	"testing"
)

func TestSyntheticVoiceGuardrailRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "is_enabled": true
}`
	assertRoundTrip(t, wire, new(SyntheticVoiceGuardrail))
}
