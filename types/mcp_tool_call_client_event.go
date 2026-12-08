package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type McpToolCallClientEvent struct {
	McpToolCall     *McpToolCallClientEventMcpToolCall `json:"mcp_tool_call" xml:"mcp_tool_call" required:"true"`
	extraProperties map[string]interface{}
}

func (m *McpToolCallClientEvent) GetMcpToolCall() (value *McpToolCallClientEventMcpToolCall) {
	if m == nil {
		return
	}
	return m.McpToolCall
}

func (m *McpToolCallClientEvent) SetMcpToolCall(mcpToolCall *McpToolCallClientEventMcpToolCall) {
	m.McpToolCall = mcpToolCall
}

func (m *McpToolCallClientEvent) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m McpToolCallClientEvent) String() string {
	jsonData, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "error converting struct: McpToolCallClientEvent to string"
	}
	return string(jsonData)
}

func (m *McpToolCallClientEvent) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, m); err != nil {
		return err
	}
	type alias McpToolCallClientEvent
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*m = McpToolCallClientEvent(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *m, "type")
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	return nil
}

func (m *McpToolCallClientEvent) MarshalJSON() ([]byte, error) {
	type embed McpToolCallClientEvent
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	return json.Marshal(marshaler)
}
