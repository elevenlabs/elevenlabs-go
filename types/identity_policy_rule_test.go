package types

import (
	"testing"
)

func TestIdentityPolicyRuleRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "verification_method": "unverified"
}`
	assertRoundTrip(t, wire, new(IdentityPolicyRule))
}
