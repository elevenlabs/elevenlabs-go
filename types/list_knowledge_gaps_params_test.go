package types

import (
	"testing"
)

func TestListKnowledgeGapsParamsRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "smb_tool_type": "list_knowledge_gaps"
}`
	assertRoundTrip(t, wire, new(ListKnowledgeGapsParams))
}
