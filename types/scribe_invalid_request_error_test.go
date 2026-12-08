package types

import (
	"testing"
)

func TestScribeInvalidRequestErrorRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "invalid_request",
  "error": "value",
  "channel_index": 123
}`
	assertRoundTrip(t, wire, new(ScribeInvalidRequestError))
}
