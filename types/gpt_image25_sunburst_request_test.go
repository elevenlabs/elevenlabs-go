package types

import (
	"testing"
)

func TestGptImage25SunburstRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "webhook": {
    "type": "all"
  },
  "prompt": "value",
  "images": [
    {
      "type": "generation",
      "generation_id": "value"
    }
  ],
  "mask": {
    "type": "generation",
    "generation_id": "value"
  },
  "quality": "low",
  "aspect_ratio": "auto",
  "resolution": "1K",
  "background": "transparent",
  "model_id": "gpt-image-2.5-sunburst"
}`
	assertRoundTrip(t, wire, new(GptImage25SunburstRequest))
}
