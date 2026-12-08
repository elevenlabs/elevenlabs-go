package types

import (
	"testing"
)

func TestKeytermsUpdatedRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "keyterms_updated",
  "channel_index": 123,
  "keyterm_count": 123
}`
	assertRoundTrip(t, wire, new(KeytermsUpdated))
}
