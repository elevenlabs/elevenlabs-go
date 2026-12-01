package types

import (
	"testing"
)

func TestTextToDialogueMultiClientMessageRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "inputs": [
    {
      "text": "value",
      "voice_id": "value",
      "new_turn": true
    }
  ],
  "flush": true,
  "close_socket": true,
  "keep_alive": true,
  "xi_api_key": "value",
  "authorization": "value",
  "single_use_token": "value",
  "voices": [
    "value"
  ],
  "voice_settings": {
    "stability": 0.5,
    "similarity": 0.5,
    "clone_strength": 0.5
  },
  "pronunciation_dictionary_locators": [
    {
      "pronunciation_dictionary_id": "value",
      "version_id": "value"
    }
  ],
  "context_id": "value",
  "close_context": true
}`
	assertRoundTrip(t, wire, new(TextToDialogueMultiClientMessage))
}
