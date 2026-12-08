package types

import (
	"testing"
)

func TestGetMemberUsageLimitResponseModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "usage_limit": 123
}`
	assertRoundTrip(t, wire, new(GetMemberUsageLimitResponseModel))
}
