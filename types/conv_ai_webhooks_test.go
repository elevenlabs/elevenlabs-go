package types

import (
	"testing"
)

func TestConvAiWebhooksRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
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
}`
	assertRoundTrip(t, wire, new(ConvAiWebhooks))
}

func TestConvAiWebhooksRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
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
}`
	assertRoundTrip(t, wire, new(ConvAiWebhooks))
}
