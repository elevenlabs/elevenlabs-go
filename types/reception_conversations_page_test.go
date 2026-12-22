package types

import (
	"testing"
)

func TestReceptionConversationsPageRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "conversations": [
    {
      "conversation_id": "value",
      "workspace_id": "value",
      "agent_id": "value",
      "channel": "phone",
      "direction": "inbound",
      "call_sid": "value",
      "status": "initiated",
      "start_time_unix_secs": 123,
      "call_duration_secs": 123,
      "usage": {
        "channels": [
          {
            "channel": "phone",
            "quantity": 9.99
          }
        ],
        "llm_tokens": [
          {
            "charge_type": "llm_input_tokens",
            "model": "gpt-4o-mini",
            "quantity": 9.99
          }
        ],
        "state": "within_allowance"
      },
      "analysis": {
        "title": "value",
        "summary": "value",
        "intent": "value",
        "priority": "emergency",
        "is_spam": true
      }
    }
  ],
  "next_cursor": "value",
  "has_more": true
}`
	assertRoundTrip(t, wire, new(ReceptionConversationsPage))
}
