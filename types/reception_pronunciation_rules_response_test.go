package types

import (
	"testing"
)

func TestReceptionPronunciationRulesResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "rules": [
    {
      "word": "value",
      "pronunciation": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(ReceptionPronunciationRulesResponse))
}
