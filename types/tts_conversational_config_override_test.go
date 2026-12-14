package types

import (
	"testing"
)

func TestTtsConversationalConfigOverrideRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "model_id": "eleven_turbo_v2",
  "voice_id": "value",
  "supported_voices": [
    {
      "label": "value",
      "voice_id": "value",
      "description": "value",
      "language": "value",
      "model_family": "turbo",
      "optimize_streaming_latency": 123,
      "stability": 0.5,
      "speed": 1.2,
      "similarity_boost": 0.5,
      "clone_strength": 0.5,
      "gain_db": 9.99
    }
  ],
  "stability": 9.99,
  "speed": 9.99,
  "similarity_boost": 9.99,
  "clone_strength": 9.99,
  "gain_db": 9.99,
  "pronunciation_dictionary_locators": [
    {
      "pronunciation_dictionary_id": "value",
      "version_id": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(TtsConversationalConfigOverride))
}

func TestTtsConversationalConfigOverrideRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "model_id": "eleven_turbo_v2",
  "voice_id": "value",
  "supported_voices": [
    {
      "label": "value",
      "voice_id": "value",
      "description": "value",
      "language": "value",
      "model_family": "turbo",
      "optimize_streaming_latency": 123,
      "stability": 0.5,
      "speed": 1.2,
      "similarity_boost": 0.5,
      "clone_strength": 0.5,
      "gain_db": 9.99
    }
  ],
  "stability": 9.99,
  "speed": 9.99,
  "similarity_boost": 9.99,
  "clone_strength": 9.99,
  "gain_db": 9.99,
  "pronunciation_dictionary_locators": [
    {
      "pronunciation_dictionary_id": "value",
      "version_id": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(TtsConversationalConfigOverride))
}
