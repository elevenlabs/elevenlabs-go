package types

import (
	"testing"
)

func TestAnswerKnowledgeGapParamsRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "smb_tool_type": "answer_knowledge_gap"
}`
	assertRoundTrip(t, wire, new(AnswerKnowledgeGapParams))
}
