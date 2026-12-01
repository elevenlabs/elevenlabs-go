package types

import (
	"testing"
)

func TestProcedureVisibilityInputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "expression": {
    "type": "string_literal",
    "value": "value"
  }
}`
	assertRoundTrip(t, wire, new(ProcedureVisibilityInput))
}
