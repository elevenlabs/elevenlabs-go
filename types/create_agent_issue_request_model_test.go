package types

import (
	"testing"
)

func TestCreateAgentIssueRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "conversation_id": "value",
  "title": "value",
  "qa_comment": "value",
  "turn_comments": [
    {
      "turn_index": 123,
      "comment": "value"
    }
  ],
  "priority": "low"
}`
	assertRoundTrip(t, wire, new(CreateAgentIssueRequestModel))
}

func TestCreateAgentIssueRequestModelRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "conversation_id": "value",
  "title": "value",
  "qa_comment": "value",
  "turn_comments": [
    {
      "turn_index": 123,
      "comment": "value"
    }
  ],
  "priority": "low"
}`
	assertRoundTrip(t, wire, new(CreateAgentIssueRequestModel))
}
