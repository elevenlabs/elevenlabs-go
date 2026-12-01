package agents

import (
	"testing"
)

func TestFindAgentsUserByIdentityRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "namespace": "value",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(FindAgentsUserByIdentityRequestModel))
}
