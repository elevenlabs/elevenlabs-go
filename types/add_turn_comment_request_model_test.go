package types

import (
	"testing"
)

func TestAddTurnCommentRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "turn_index": 123,
  "comment": "value"
}`
	assertRoundTrip(t, wire, new(AddTurnCommentRequestModel))
}

func TestAddTurnCommentRequestModelRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "turn_index": 123,
  "comment": "value"
}`
	assertRoundTrip(t, wire, new(AddTurnCommentRequestModel))
}
