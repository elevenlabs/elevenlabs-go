package types

import (
	"testing"
)

func TestResellerWelcomeCopyIntroItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyIntroItem))
}
