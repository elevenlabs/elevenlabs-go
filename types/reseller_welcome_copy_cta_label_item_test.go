package types

import (
	"testing"
)

func TestResellerWelcomeCopyCtaLabelItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "text",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopyCtaLabelItem))
}
