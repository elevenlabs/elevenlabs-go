package types

import (
	"testing"
)

func TestAstNodeInputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "string_literal",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(AstNodeInput))
}

func TestAstNodeInputRoundTrip2(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "string_literal",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(AstNodeInput))
}

func TestAstNodeInputRoundTrip3(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "string_literal",
  "value": "value"
}`
	assertRoundTrip(t, wire, new(AstNodeInput))
}
