package types

import (
	"testing"
)

func TestSubtitlingFinalTranscriptRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "final_transcript",
  "text": "value",
  "language_code": "value"
}`
	assertRoundTrip(t, wire, new(SubtitlingFinalTranscript))
}
