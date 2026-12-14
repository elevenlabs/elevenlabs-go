package types

import (
	"testing"
)

func TestGetConvAiSettingsResponseModelRoundTrip(t *testing.T) {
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
  },
  "can_use_mcp_servers": true,
  "rag_retention_period_days": 30,
  "conversation_embedding_retention_days": 123,
  "default_livekit_stack": "standard",
  "user_memory": {
    "retention_days": 123
  }
}`
	assertRoundTrip(t, wire, new(GetConvAiSettingsResponseModel))
}
