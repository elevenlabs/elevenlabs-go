package types

import (
	"testing"
)

func TestAddIssueCommentRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "comment": "value"
}`
	assertRoundTrip(t, wire, new(AddIssueCommentRequestModel))
}

func TestAddIssueCommentRequestModelRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "comment": "value"
}`
	assertRoundTrip(t, wire, new(AddIssueCommentRequestModel))
}
