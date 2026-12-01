package types

import (
	"testing"
)

func TestSipColdConferenceTransferConfigInputCustomSipHeadersItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "static",
  "key": "value",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(SipColdConferenceTransferConfigInputCustomSipHeadersItem))
}
