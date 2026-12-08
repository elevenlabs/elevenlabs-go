package types

import (
	"testing"
)

func TestScribeInsufficientAudioActivityErrorRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "insufficient_audio_activity",
  "error": "value",
  "channel_index": 123
}`
	assertRoundTrip(t, wire, new(ScribeInsufficientAudioActivityError))
}
