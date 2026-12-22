package types

import (
	"testing"
)

func TestReceptionConversationDetailRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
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
  },
  "recording_available": true,
  "transcript": [
    {
      "role": "receptionist",
      "message": "value",
      "time_in_call_secs": 123
    }
  ],
  "messages": [
    {
      "message_id": "value",
      "body": "value",
      "from_name": "value",
      "from_phone": "value",
      "phone_verified": true,
      "label": "value",
      "priority": "emergency",
      "created_at_unix": 123
    }
  ],
  "knowledge_gaps": [
    {
      "knowledge_gap_id": "value",
      "question": "value",
      "answer": "value",
      "status": "open",
      "created_at_unix": 123
    }
  ]
}`
	assertRoundTrip(t, wire, new(ReceptionConversationDetail))
}
