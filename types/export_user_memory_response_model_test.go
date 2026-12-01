package types

import (
	"testing"
)

func TestExportUserMemoryResponseModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "agent_id": "value",
  "user_id": "value",
  "exported_at_unix_secs": 123,
  "entities": [
    {
      "id": "value",
      "name": "value",
      "type": "value",
      "is_user": true,
      "relations": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ],
      "facts": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ],
      "events": [
        {
          "id": "value",
          "attribute": "value",
          "text": "value",
          "valid_from": "2024-01-01",
          "valid_to": "2024-01-01",
          "learned_at_unix_secs": 123,
          "invalidated_at_unix_secs": 123,
          "reference_count": 123,
          "last_seen_conversation_id": "value"
        }
      ]
    }
  ]
}`
	assertRoundTrip(t, wire, new(ExportUserMemoryResponseModel))
}
