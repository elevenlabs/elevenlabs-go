package types

import (
	"testing"
)

func TestRenderedUserMemoryFactRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "id": "value",
  "attribute": "value",
  "text": "value",
  "valid_from": "2024-01-01",
  "valid_to": "2024-01-01",
  "learned_at_unix_secs": 123,
  "invalidated_at_unix_secs": 123,
  "reference_count": 123,
  "last_seen_conversation_id": "value"
}`
	assertRoundTrip(t, wire, new(RenderedUserMemoryFact))
}
