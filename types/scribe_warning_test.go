package types

import (
	"testing"
)

func TestScribeWarningRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "warning",
  "channel_index": 123,
  "warning": "value"
}`
	assertRoundTrip(t, wire, new(ScribeWarning))
}
