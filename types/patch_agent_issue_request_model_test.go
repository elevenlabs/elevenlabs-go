package types

import (
	"testing"
)

func TestPatchAgentIssueRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "title": "value",
  "qa_comment": "value",
  "status": "open",
  "assignee_user_id": "value",
  "priority": "low"
}`
	assertRoundTrip(t, wire, new(PatchAgentIssueRequestModel))
}

func TestPatchAgentIssueRequestModelRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "title": "value",
  "qa_comment": "value",
  "status": "open",
  "assignee_user_id": "value",
  "priority": "low"
}`
	assertRoundTrip(t, wire, new(PatchAgentIssueRequestModel))
}
