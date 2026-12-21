package types

import (
	"testing"
)

func TestReceptionTranscriptTurnRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "role": "receptionist",
  "message": "value",
  "time_in_call_secs": 123
}`
	assertRoundTrip(t, wire, new(ReceptionTranscriptTurn))
}
