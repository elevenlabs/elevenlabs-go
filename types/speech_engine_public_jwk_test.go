package types

import (
	"testing"
)

func TestSpeechEnginePublicJwkRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "kid": "value",
  "kty": "AKP",
  "alg": "ML-DSA-44",
  "use": "sig",
  "pub": "value"
}`
	assertRoundTrip(t, wire, new(SpeechEnginePublicJwk))
}
