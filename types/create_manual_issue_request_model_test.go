package types

import (
	"testing"
)

func TestCreateManualIssueRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "title": "value",
  "qa_comment": "value",
  "priority": "low"
}`
	assertRoundTrip(t, wire, new(CreateManualIssueRequestModel))
}

func TestCreateManualIssueRequestModelRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "title": "value",
  "qa_comment": "value",
  "priority": "low"
}`
	assertRoundTrip(t, wire, new(CreateManualIssueRequestModel))
}
