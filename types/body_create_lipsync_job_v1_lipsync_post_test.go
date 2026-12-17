package types

import (
	"testing"
)

func TestBodyCreateLipsyncJobV1LipsyncPostRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "video_url": "value",
  "audio_url": "value",
  "model_id": "eleven_lipsync_v1",
  "reference": "value"
}`
	assertRoundTrip(t, wire, new(BodyCreateLipsyncJobV1LipsyncPost))
}
