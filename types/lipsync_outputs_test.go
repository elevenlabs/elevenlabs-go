package types

import (
	"testing"
)

func TestLipsyncOutputsRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "synced_video": "value"
}`
	assertRoundTrip(t, wire, new(LipsyncOutputs))
}
