package types

import (
	"testing"
)

func TestKeytermsUpdateRejectedRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "keyterms_update_rejected",
  "channel_index": 123,
  "reason": "too_many_terms",
  "detail": "value"
}`
	assertRoundTrip(t, wire, new(KeytermsUpdateRejected))
}
