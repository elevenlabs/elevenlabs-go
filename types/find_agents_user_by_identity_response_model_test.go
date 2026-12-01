package types

import (
	"testing"
)

func TestFindAgentsUserByIdentityResponseModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "user_id": "value",
  "identity_id": "value"
}`
	assertRoundTrip(t, wire, new(FindAgentsUserByIdentityResponseModel))
}
