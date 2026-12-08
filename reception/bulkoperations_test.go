package reception

import (
	"testing"
)

func TestCreateBulkOperationRequestRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "operation": "value",
  "idempotency_key": "value",
  "rows": [
    {
      "key": {}
    }
  ]
}`
	assertRoundTrip(t, wire, new(CreateBulkOperationRequest))
}
