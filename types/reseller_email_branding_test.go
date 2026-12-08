package types

import (
	"testing"
)

func TestResellerEmailBrandingRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "language": "en"
}`
	assertRoundTrip(t, wire, new(ResellerEmailBranding))
}
