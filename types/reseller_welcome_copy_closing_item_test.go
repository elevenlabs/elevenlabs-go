package types

import (
	"testing"
)

func TestResellerWelcomeCopyClosingItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyClosingItem))
}
