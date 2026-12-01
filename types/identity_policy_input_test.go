package types

import (
	"testing"
)

func TestIdentityPolicyInputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "rules": [
    {
      "verification_method": "unverified"
    }
  ]
}`
	assertRoundTrip(t, wire, new(IdentityPolicyInput))
}
