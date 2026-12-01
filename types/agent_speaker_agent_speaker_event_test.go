package types

import (
	"testing"
)

func TestAgentSpeakerAgentSpeakerEventRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "voice_id": "value",
  "event_id": 123
}`
	assertRoundTrip(t, wire, new(AgentSpeakerAgentSpeakerEvent))
}
