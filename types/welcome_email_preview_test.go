package types

import (
	"testing"
)

func TestWelcomeEmailPreviewRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "brand_values": {
    "key": "value"
  },
  "from_line": "value",
  "product_name": "value",
  "logo_url": "value",
  "brand_color": "value",
  "button_text_color": "value"
}`
	assertRoundTrip(t, wire, new(WelcomeEmailPreview))
}
