package language

import (
	"testing"
)

func TestDubbingBulkTargetSegmentUpdateRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "segments": {
    "key": {
      "translation": "value"
    }
  }
}`
	assertRoundTrip(t, wire, new(DubbingBulkTargetSegmentUpdateRequest))
}

func TestBodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePostRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "segment_ids": [
    "value"
  ]
}`
	assertRoundTrip(t, wire, new(BodyRegenerateDubbingTargetV1DubbingProjectProjectIdLanguageLanguageIdTranscriptRegeneratePost))
}
