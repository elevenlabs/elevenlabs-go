package types

import (
	"testing"
)

func TestTicketEventThirdPartyAuthorResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "id": "value",
  "first_name": "value",
  "last_name": "value",
  "full_name": "value",
  "email": "value",
  "type": "third_party"
}`
	assertRoundTrip(t, wire, new(TicketEventThirdPartyAuthorResponse))
}
