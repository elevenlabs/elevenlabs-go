package types

import (
	"testing"
)

func TestMergeAgentIssuesRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "source_issue_ids": [
    "value"
  ],
  "source_ticket_ids": [
    "value"
  ]
}`
	assertRoundTrip(t, wire, new(MergeAgentIssuesRequestModel))
}

func TestMergeAgentIssuesRequestModelRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "source_issue_ids": [
    "value"
  ],
  "source_ticket_ids": [
    "value"
  ]
}`
	assertRoundTrip(t, wire, new(MergeAgentIssuesRequestModel))
}
