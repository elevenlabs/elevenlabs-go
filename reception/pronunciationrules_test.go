package reception

import (
	"testing"
)

func TestReceptionSetPronunciationRulesRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "rules": [
    {
      "word": "value",
      "pronunciation": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(ReceptionSetPronunciationRulesRequest))
}
