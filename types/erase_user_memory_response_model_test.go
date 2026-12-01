package types

import (
	"testing"
)

func TestEraseUserMemoryResponseModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "erased_at_unix_secs": 123,
  "opted_out": true
}`
	assertRoundTrip(t, wire, new(EraseUserMemoryResponseModel))
}
