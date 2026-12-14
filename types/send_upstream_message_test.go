package types

import (
	"testing"
)

func TestSendUpstreamMessageRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "init_ack",
  "auth_scheme": "ml-dsa-44",
  "sdk_name": "value",
  "sdk_version": "value"
}`
	assertRoundTrip(t, wire, new(SendUpstreamMessage))
}
