package types

import (
	"testing"
)

func TestResellerWelcomeCopyRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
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
}`
	assertRoundTrip(t, wire, new(ResellerWelcomeCopy))
}
