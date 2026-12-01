package types

import (
	"testing"
)

func TestUserMemorySettingsOutputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "enabled": true,
  "scale": "minimal",
  "identity_policy": {
    "rules": [
      {
        "verification_method": "unverified"
      }
    ]
  }
}`
	assertRoundTrip(t, wire, new(UserMemorySettingsOutput))
}
