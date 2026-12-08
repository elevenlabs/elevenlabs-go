package types

import (
	"testing"
)

func TestPlaceholderBlockRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "placeholder",
  "key": "value"
}`
	assertRoundTrip(t, wire, new(PlaceholderBlock))
}
