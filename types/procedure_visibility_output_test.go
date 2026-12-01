package types

import (
	"testing"
)

func TestProcedureVisibilityOutputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "expression": {
    "type": "string_literal",
    "value": "value"
  }
}`
	assertRoundTrip(t, wire, new(ProcedureVisibilityOutput))
}

func TestProcedureVisibilityOutputRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "expression": {
    "type": "string_literal",
    "value": "value"
  }
}`
	assertRoundTrip(t, wire, new(ProcedureVisibilityOutput))
}

func TestProcedureVisibilityOutputRoundTrip3(t *testing.T) {
	t.Parallel()
	const wire = `{
  "expression": {
    "type": "string_literal",
    "value": "value"
  }
}`
	assertRoundTrip(t, wire, new(ProcedureVisibilityOutput))
}
