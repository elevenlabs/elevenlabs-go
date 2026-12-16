package types

import (
	"testing"
)

func TestEagerEndOfTurnRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "eager_end_of_turn",
  "channel_index": 123,
  "text": "value",
  "turn_probability": 9.99
}`
	assertRoundTrip(t, wire, new(EagerEndOfTurn))
}
