package types

import (
	"testing"
)

func TestSipColdConferenceTransferConfigOutputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "custom_sip_headers": [
    {
      "type": "static",
      "key": "value",
      "value": "value"
    }
  ],
  "transfer_destination": {
    "destination": "value",
    "type": "phone"
  },
  "type": "sip_cold_conference_transfer"
}`
	assertRoundTrip(t, wire, new(SipColdConferenceTransferConfigOutput))
}
