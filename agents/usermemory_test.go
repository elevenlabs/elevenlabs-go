package agents

import (
	"testing"
)

func TestEraseUserMemoryRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "user_id": "value",
  "opt_out": true
}`
	assertRoundTrip(t, wire, new(EraseUserMemoryRequestModel))
}

func TestExportUserMemoryRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "user_id": "value"
}`
	assertRoundTrip(t, wire, new(ExportUserMemoryRequestModel))
}
