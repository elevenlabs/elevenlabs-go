package types

import (
	"testing"
)

func TestClientToolResultItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "client_tool_result",
  "tool_call_id": "value",
  "result": "value",
  "is_error": true,
  "error_type": "user_rejected",
  "files": [
    {
      "type": "file",
      "source": {
        "type": "base64",
        "filename": "value",
        "media_type": "image/png",
        "data": "value"
      }
    }
  ]
}`
	assertRoundTrip(t, wire, new(ClientToolResultItem))
}
