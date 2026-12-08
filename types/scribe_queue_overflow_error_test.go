package types

import (
	"testing"
)

func TestScribeQueueOverflowErrorRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "queue_overflow",
  "error": "value",
  "channel_index": 123
}`
	assertRoundTrip(t, wire, new(ScribeQueueOverflowError))
}
