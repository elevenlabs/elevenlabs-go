package types

import (
	"testing"
)

func TestUpdateStateToolSuccessModelOutputRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "result_type": "update_state_success",
  "status": "success",
  "updates": {
    "key": {}
  }
}`
	assertRoundTrip(t, wire, new(UpdateStateToolSuccessModelOutput))
}
