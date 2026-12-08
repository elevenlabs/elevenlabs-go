package types

import (
	"testing"
)

func TestAgentResponseMetadataStreamedEventRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "agent_response_metadata_event": {
    "metadata": {
      "key": {}
    },
    "event_id": 123
  },
  "type": "agent_response_metadata"
}`
	assertRoundTrip(t, wire, new(AgentResponseMetadataStreamedEvent))
}
