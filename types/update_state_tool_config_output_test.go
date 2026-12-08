package types

import (
	"testing"
)

func TestUpdateStateToolConfigOutputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "system_tool_type": "update_state",
  "updates": [
    {
      "type": "dynamic_variable",
      "variable_name": "value",
      "expression": {
        "type": "string_literal",
        "value": "value"
      },
      "required": true
    }
  ]
}`
	assertRoundTrip(t, wire, new(UpdateStateToolConfigOutput))
}
