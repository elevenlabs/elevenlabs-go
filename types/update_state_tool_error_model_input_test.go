package types

import (
	"testing"
)

func TestUpdateStateToolErrorModelInputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "result_type": "update_state_error",
  "status": "error",
  "error": "value"
}`
	assertRoundTrip(t, wire, new(UpdateStateToolErrorModelInput))
}
