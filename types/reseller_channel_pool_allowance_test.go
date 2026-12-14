package types

import (
	"testing"
)

func TestResellerChannelPoolAllowanceRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "channels": [
    "phone"
  ],
  "included_units": 9.99
}`
	assertRoundTrip(t, wire, new(ResellerChannelPoolAllowance))
}
