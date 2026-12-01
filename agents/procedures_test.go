package agents

import (
	"testing"
)

func TestCreateProcedureRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "name": "value",
  "content": "value",
  "type": "free_form",
  "trigger": "value",
  "folder_parent_id": "value",
  "visibility": {
    "expression": {
      "type": "string_literal",
      "value": "value"
    }
  }
}`
	assertRoundTrip(t, wire, new(CreateProcedureRequestModel))
}

func TestUpdateProcedureVisibilityRequestModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "visibility": {
    "expression": {
      "type": "string_literal",
      "value": "value"
    }
  }
}`
	assertRoundTrip(t, wire, new(UpdateProcedureVisibilityRequestModel))
}
