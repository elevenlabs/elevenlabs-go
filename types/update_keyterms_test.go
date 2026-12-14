package types

import (
	"testing"
)

func TestUpdateKeytermsRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "update_keyterms",
  "keyterms": [
    "value"
  ]
}`
	assertRoundTrip(t, wire, new(UpdateKeyterms))
}
