package types

import (
	"testing"
)

func TestUpdateStateToolErrorModelOutputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "result_type": "update_state_error",
  "status": "error",
  "error": "value"
}`
	assertRoundTrip(t, wire, new(UpdateStateToolErrorModelOutput))
}
