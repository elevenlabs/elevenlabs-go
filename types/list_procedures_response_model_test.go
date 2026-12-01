package types

import (
	"testing"
)

func TestListProceduresResponseModelRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "procedures": [
    {
      "procedure_id": "value",
      "version_id": "value",
      "name": "value",
      "type": "free_form",
      "trigger": "value",
      "referenced_tool_ids": [
        "value"
      ],
      "referenced_kb_ids": [
        "value"
      ],
      "referenced_procedure_ids": [
        "value"
      ],
      "referenced_dynamic_variables": [
        "value"
      ],
      "written_dynamic_variables": [
        "value"
      ],
      "folder_parent_id": "value",
      "visibility": {
        "expression": {
          "type": "string_literal",
          "value": "value"
        }
      },
      "has_draft": true
    }
  ]
}`
	assertRoundTrip(t, wire, new(ListProceduresResponseModel))
}
