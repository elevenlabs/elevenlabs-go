package types

import (
	"testing"
)

func TestBulkOperationCountsRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "total": 123,
  "succeeded": 123,
  "failed": 123,
  "pending": 123
}`
	assertRoundTrip(t, wire, new(BulkOperationCounts))
}
