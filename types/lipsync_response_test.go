package types

import (
	"testing"
)

func TestLipsyncResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "lipsync_id": "value",
  "status": "preparing",
  "model_id": "value",
  "reference": "value",
  "duration_s": 9.99,
  "outputs": {
    "synced_video": "value"
  },
  "error": {
    "code": "value",
    "message": "value",
    "retryable": true
  },
  "created_at": "2024-01-01T00:00:00Z",
  "completed_at": "2024-01-01T00:00:00Z",
  "expires_at": "2024-01-01T00:00:00Z"
}`
	assertRoundTrip(t, wire, new(LipsyncResponse))
}
