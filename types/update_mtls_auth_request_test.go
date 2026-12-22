package types

import (
	"testing"
)

func TestUpdateMtlsAuthRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "auth_type": "mtls",
  "provider": "value",
  "client_certificate": "value",
  "client_key": "value",
  "ca_certificate": "value",
  "key_passphrase": "value"
}`
	assertRoundTrip(t, wire, new(UpdateMtlsAuthRequest))
}
