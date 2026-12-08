package types

import (
	"testing"
)

func TestBulkOperationErrorRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "code": "value",
  "message": "value"
}`
	assertRoundTrip(t, wire, new(BulkOperationError))
}
