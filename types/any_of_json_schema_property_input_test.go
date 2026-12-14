package types

import (
	"testing"
)

func TestAnyOfJsonSchemaPropertyInputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "any_of": [
    {
      "property_kind": "array",
      "description": "value",
      "dynamic_variable": "value",
      "constant_value": {
        "key": {}
      },
      "is_omitted": true,
      "type": "object",
      "required": [
        "value"
      ],
      "properties": {
        "key": {
          "type": "boolean",
          "description": "value",
          "enum": [
            "value"
          ],
          "is_system_provided": true,
          "dynamic_variable": "value",
          "allowed_values": {
            "dynamic_variable": "value",
            "skip_if_missing": true
          },
          "allowed_values_dynamic_variable": "value",
          "constant_value": "value",
          "is_omitted": true
        }
      },
      "required_constraints": {
        "any_of": [
          {
            "required": [
              "value"
            ]
          }
        ],
        "all_of": [
          {
            "required": [
              "value"
            ]
          }
        ]
      },
      "additional_properties": {
        "type": "boolean",
        "description": "value",
        "enum": [
          "value"
        ],
        "is_system_provided": true,
        "dynamic_variable": "value",
        "allowed_values": {
          "dynamic_variable": "value",
          "skip_if_missing": true
        },
        "allowed_values_dynamic_variable": "value",
        "constant_value": "value",
        "is_omitted": true
      }
    }
  ],
  "discriminator": "value",
  "description": "value"
}`
	assertRoundTrip(t, wire, new(AnyOfJsonSchemaPropertyInput))
}
