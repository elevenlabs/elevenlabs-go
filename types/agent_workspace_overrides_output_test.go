package types

import (
	"testing"
)

func TestAgentWorkspaceOverridesOutputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "conversation_initiation_client_data_webhook": {
    "url": "value",
    "request_headers": {
      "key": "value"
    }
  },
  "webhooks": {
    "post_call_webhook_id": "value",
    "events": [
      "transcript"
    ],
    "transcript_format": "json",
    "include_envelope": true,
    "exclude_transcript": true,
    "lite_payload": true,
    "audio_as_url": true,
    "send_audio": true
  }
}`
	assertRoundTrip(t, wire, new(AgentWorkspaceOverridesOutput))
}
