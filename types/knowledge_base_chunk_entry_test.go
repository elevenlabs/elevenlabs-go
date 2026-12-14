package types

import (
	"testing"
)

func TestKnowledgeBaseChunkEntryRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "chunk",
  "document_id": "value",
  "content": "value",
  "source_url": "value"
}`
	assertRoundTrip(t, wire, new(KnowledgeBaseChunkEntry))
}
