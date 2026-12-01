package types

import (
	"testing"
)

func TestAgentSpeakerRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "agent_speaker_event": {
    "voice_id": "value",
    "event_id": 123
  },
  "type": "agent_speaker"
}`
	assertRoundTrip(t, wire, new(AgentSpeaker))
}
