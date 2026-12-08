package types

import (
	"testing"
)

func TestBulkOperationRowResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "row": 123,
  "status": "pending",
  "workspace_id": "value",
  "error": {
    "code": "value",
    "message": "value"
  },
  "result": {
    "key": {}
  }
}`
	assertRoundTrip(t, wire, new(BulkOperationRowResponse))
}
