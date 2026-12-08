package types

import (
	"testing"
)

func TestBulkOperationResponseRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "batch_id": "value",
  "operation": "value",
  "status": "pending",
  "error": {
    "code": "value",
    "message": "value"
  },
  "counts": {
    "total": 123,
    "succeeded": 123,
    "failed": 123,
    "pending": 123
  },
  "created_at_unix": 123,
  "updated_at_unix": 123,
  "completed_at_unix": 123,
  "rows": [
    {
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
    }
  ]
}`
	assertRoundTrip(t, wire, new(BulkOperationResponse))
}
