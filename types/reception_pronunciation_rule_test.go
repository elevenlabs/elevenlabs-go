package types

import (
	"testing"
)

func TestReceptionPronunciationRuleRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "word": "value",
  "pronunciation": "value"
}`
	assertRoundTrip(t, wire, new(ReceptionPronunciationRule))
}
