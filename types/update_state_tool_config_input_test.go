package types

import (
	"testing"
)

func TestUpdateStateToolConfigInputRoundTrip(t *testing.T) {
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
	assertRoundTrip(t, wire, new(UpdateStateToolConfigInput))
}
