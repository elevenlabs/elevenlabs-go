package types

import (
	"testing"
)

func TestOpenAiSessionConfigInputToolsItemRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "type": "function",
  "name": "value",
  "description": "value",
  "parameters": {
    "key": {}
  },
  "response_timeout_secs": 123
}`
	assertRoundTrip(t, wire, new(OpenAiSessionConfigInputToolsItem))
}
