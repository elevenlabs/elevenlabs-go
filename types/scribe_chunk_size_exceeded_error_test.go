package types

import (
	"testing"
)

func TestScribeChunkSizeExceededErrorRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "chunk_size_exceeded",
  "error": "value",
  "channel_index": 123
}`
	assertRoundTrip(t, wire, new(ScribeChunkSizeExceededError))
}
