package types

import (
	"testing"
)

func TestResellerWelcomeCopyGreetingItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyGreetingItem))
}
