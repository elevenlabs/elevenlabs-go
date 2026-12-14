package types

import (
	"testing"
)

func TestKnowledgeBaseDocumentEntryRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "document",
  "document_id": "value",
  "content": "value",
  "truncated": true
}`
	assertRoundTrip(t, wire, new(KnowledgeBaseDocumentEntry))
}
