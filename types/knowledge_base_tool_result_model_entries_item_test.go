package types

import (
	"testing"
)

func TestKnowledgeBaseToolResultModelEntriesItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "document",
  "document_id": "value",
  "content": "value",
  "truncated": true
}`
	assertRoundTrip(t, wire, new(KnowledgeBaseToolResultModelEntriesItem))
}
