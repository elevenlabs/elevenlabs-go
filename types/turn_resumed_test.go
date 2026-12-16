package types

import (
	"testing"
)

func TestTurnResumedRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "turn_resumed",
  "channel_index": 123,
  "text": "value"
}`
	assertRoundTrip(t, wire, new(TurnResumed))
}
