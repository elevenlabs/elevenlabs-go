package types

import (
	"testing"
)

func TestLiteralJsonSchemaPropertyRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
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
}`
	assertRoundTrip(t, wire, new(LiteralJsonSchemaProperty))
}

func TestLiteralJsonSchemaPropertyRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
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
}`
	assertRoundTrip(t, wire, new(LiteralJsonSchemaProperty))
}
