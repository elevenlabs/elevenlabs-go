package types

import (
	"testing"
)

func TestMcpToolCallClientEventRoundTrip(t *testing.T) {
	t.Parallel()
	const wire = `{
  "mcp_tool_call": {
    "service_id": "value",
    "tool_call_id": "value",
    "tool_name": "value",
    "tool_description": "value",
    "parameters": {
      "key": {}
    },
    "timestamp": "value",
    "state": "loading"
  },
  "type": "mcp_tool_call"
}`
	assertRoundTrip(t, wire, new(McpToolCallClientEvent))
}
