package types

import (
	"testing"
)

func TestReceptionConversationAnalysisRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "title": "value",
  "summary": "value",
  "intent": "value",
  "priority": "emergency",
  "is_spam": true
}`
	assertRoundTrip(t, wire, new(ReceptionConversationAnalysis))
}
