package types

import (
	"testing"
)

func TestSpeechEngineUpstreamAuthConfigRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "issuer": "value",
  "keys": [
    {
      "kid": "value",
      "kty": "AKP",
      "alg": "ML-DSA-44",
      "use": "sig",
      "pub": "value"
    }
  ]
}`
	assertRoundTrip(t, wire, new(SpeechEngineUpstreamAuthConfig))
}
