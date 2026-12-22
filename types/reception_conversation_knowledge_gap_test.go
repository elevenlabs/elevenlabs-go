package types

import (
	"testing"
)

func TestReceptionConversationKnowledgeGapRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "knowledge_gap_id": "value",
  "question": "value",
  "answer": "value",
  "status": "open",
  "created_at_unix": 123
}`
	assertRoundTrip(t, wire, new(ReceptionConversationKnowledgeGap))
}
