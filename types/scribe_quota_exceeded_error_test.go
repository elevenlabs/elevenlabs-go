package types

import (
	"testing"
)

func TestScribeQuotaExceededErrorRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "quota_exceeded",
  "error": "value",
  "channel_index": 123
}`
	assertRoundTrip(t, wire, new(ScribeQuotaExceededError))
}
