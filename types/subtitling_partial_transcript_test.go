package types

import (
	"testing"
)

func TestSubtitlingPartialTranscriptRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "partial_transcript",
  "text": "value",
  "language_code": "value"
}`
	assertRoundTrip(t, wire, new(SubtitlingPartialTranscript))
}
