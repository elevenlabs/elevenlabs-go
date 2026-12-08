package types

import (
	"testing"
)

func TestRedactedTranscriptRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "redacted_transcript",
  "channel_index": 123,
  "text": "value",
  "redacted_text": "value"
}`
	assertRoundTrip(t, wire, new(RedactedTranscript))
}
