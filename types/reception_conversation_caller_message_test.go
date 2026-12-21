package types

import (
	"testing"
)

func TestReceptionConversationCallerMessageRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "message_id": "value",
  "body": "value",
  "from_name": "value",
  "from_phone": "value",
  "phone_verified": true,
  "label": "value",
  "priority": "emergency",
  "created_at_unix": 123
}`
	assertRoundTrip(t, wire, new(ReceptionConversationCallerMessage))
}
