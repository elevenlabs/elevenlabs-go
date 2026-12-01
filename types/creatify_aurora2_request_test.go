package types

import (
	"testing"
)

func TestCreatifyAurora2RequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "webhook": {
    "type": "all"
  },
  "model_id": "creatify-aurora-2",
  "image": {
    "type": "generation",
    "generation_id": "value"
  },
  "audio": {
    "type": "generation",
    "generation_id": "value"
  },
  "resolution": "480p"
}`
	assertRoundTrip(t, wire, new(CreatifyAurora2Request))
}
