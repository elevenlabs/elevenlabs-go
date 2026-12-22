package types

import (
	"testing"
)

func TestDependentEnvironmentVariableIdentifierRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "id": "value",
  "label": "value"
}`
	assertRoundTrip(t, wire, new(DependentEnvironmentVariableIdentifier))
}
