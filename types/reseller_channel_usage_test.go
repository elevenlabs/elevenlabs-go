package types

import (
	"testing"
)

func TestResellerChannelUsageRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "channel": "phone",
  "quantity": 9.99
}`
	assertRoundTrip(t, wire, new(ResellerChannelUsage))
}

func TestResellerChannelUsageRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "channel": "phone",
  "quantity": 9.99
}`
	assertRoundTrip(t, wire, new(ResellerChannelUsage))
}
