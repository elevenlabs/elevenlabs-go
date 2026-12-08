package types

import (
	"testing"
)

func TestUpdateKeytermsRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_type": "value",
  "keyterms": [
    "value"
  ]
}`
	assertRoundTrip(t, wire, new(UpdateKeyterms))
}
