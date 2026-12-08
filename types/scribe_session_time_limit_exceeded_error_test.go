package types

import (
	"testing"
)

func TestScribeSessionTimeLimitExceededErrorRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "session_time_limit_exceeded",
  "error": "value",
  "channel_index": 123
}`
	assertRoundTrip(t, wire, new(ScribeSessionTimeLimitExceededError))
}
