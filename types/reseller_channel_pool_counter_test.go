package types

import (
	"testing"
)

func TestResellerChannelPoolCounterRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "channels": [
    "phone"
  ],
  "units_used": 9.99
}`
	assertRoundTrip(t, wire, new(ResellerChannelPoolCounter))
}
