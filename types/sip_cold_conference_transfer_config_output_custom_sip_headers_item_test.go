package types

import (
	"testing"
)

func TestSipColdConferenceTransferConfigOutputCustomSipHeadersItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "static",
  "key": "value",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(SipColdConferenceTransferConfigOutputCustomSipHeadersItem))
}
