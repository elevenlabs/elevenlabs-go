package types

import (
	"testing"
)

func TestUserMemorySettingsInputRoundTrip(t *testing.T) {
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
	assertRoundTrip(t, wire, new(UserMemorySettingsInput))
}
