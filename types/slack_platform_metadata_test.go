package types

import (
	"testing"
)

func TestSlackPlatformMetadataRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "conversation_initiation_source": "slack_integration",
  "channel_id": "value",
  "thread_ts": "value",
  "slack_user_id": "value",
  "team_id": "value",
  "trigger_message_ts": "value",
  "channel_type": "value"
}`
	assertRoundTrip(t, wire, new(SlackPlatformMetadata))
}
