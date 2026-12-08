package types

import (
	"testing"
)

func TestResellerWelcomeEmailResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "copy": {
    "details_table": [
      {
        "label": [
          {
            "type": "text",
            "value": "value"
          }
        ],
        "value": [
          {
            "type": "text",
            "value": "value"
          }
        ]
      }
    ],
    "subject": [
      {
        "type": "text",
        "value": "value"
      }
    ],
    "heading": [
      {
        "type": "text",
        "value": "value"
      }
    ],
    "greeting": [
      {
        "type": "text",
        "value": "value"
      }
    ],
    "intro": [
      {
        "type": "text",
        "value": "value"
      }
    ],
    "body": [
      {
        "type": "text",
        "value": "value"
      }
    ],
    "cta_label": [
      {
        "type": "text",
        "value": "value"
      }
    ],
    "closing": [
      {
        "type": "text",
        "value": "value"
      }
    ]
  },
  "is_default": true,
  "language": "en",
  "allowed_placeholders": [
    "value"
  ],
  "preview": {
    "brand_values": {
      "key": "value"
    },
    "from_line": "value",
    "product_name": "value",
    "logo_url": "value",
    "brand_color": "value",
    "button_text_color": "value"
  }
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeEmailResponse))
}
