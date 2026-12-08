package types

import (
	"testing"
)

func TestBulkOperationSummaryRoundTrip(t *testing.T) {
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
  "completed_at_unix": 123
}`
	assertRoundTrip(t, wire, new(BulkOperationSummary))
}
