package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type AgentToolResponseFullPayloadClientEventData struct {
	ToolName        string                   `json:"tool_name" xml:"tool_name" required:"true"`
	ToolCallId      string                   `json:"tool_call_id" xml:"tool_call_id" required:"true"`
	ToolType        string                   `json:"tool_type" xml:"tool_type" required:"true"`
	IsError         bool                     `json:"is_error" xml:"is_error" required:"true"`
	IsBlocked       *bool                    `json:"is_blocked,omitempty" xml:"is_blocked,omitempty"`
	EventId         int                      `json:"event_id" xml:"event_id" required:"true"`
	IsCalled        bool                     `json:"is_called" xml:"is_called" required:"true"`
	FullToolResult  string                   `json:"full_tool_result" xml:"full_tool_result" required:"true"`
	Truncated       *bool                    `json:"truncated,omitempty" xml:"truncated,omitempty"`
	Status          *AgentToolResponseStatus `json:"status,omitempty" xml:"status,omitempty"`
	extraProperties map[string]interface{}
}

func (a *AgentToolResponseFullPayloadClientEventData) GetToolName() (value string) {
	if a == nil {
		return
	}
	return a.ToolName
}

func (a *AgentToolResponseFullPayloadClientEventData) GetToolCallId() (value string) {
	if a == nil {
		return
	}
	return a.ToolCallId
}

func (a *AgentToolResponseFullPayloadClientEventData) GetToolType() (value string) {
	if a == nil {
		return
	}
	return a.ToolType
}

func (a *AgentToolResponseFullPayloadClientEventData) GetIsError() (value bool) {
	if a == nil {
		return
	}
	return a.IsError
}

func (a *AgentToolResponseFullPayloadClientEventData) GetIsBlocked() (value *bool) {
	if a == nil {
		return
	}
	return a.IsBlocked
}

func (a *AgentToolResponseFullPayloadClientEventData) GetEventId() (value int) {
	if a == nil {
		return
	}
	return a.EventId
}

func (a *AgentToolResponseFullPayloadClientEventData) GetIsCalled() (value bool) {
	if a == nil {
		return
	}
	return a.IsCalled
}

func (a *AgentToolResponseFullPayloadClientEventData) GetFullToolResult() (value string) {
	if a == nil {
		return
	}
	return a.FullToolResult
}

func (a *AgentToolResponseFullPayloadClientEventData) GetTruncated() (value *bool) {
	if a == nil {
		return
	}
	return a.Truncated
}

func (a *AgentToolResponseFullPayloadClientEventData) GetStatus() (value *AgentToolResponseStatus) {
	if a == nil {
		return
	}
	return a.Status
}

func (a *AgentToolResponseFullPayloadClientEventData) SetToolName(toolName string) {
	a.ToolName = toolName
}

func (a *AgentToolResponseFullPayloadClientEventData) SetToolCallId(toolCallId string) {
	a.ToolCallId = toolCallId
}

func (a *AgentToolResponseFullPayloadClientEventData) SetToolType(toolType string) {
	a.ToolType = toolType
}

func (a *AgentToolResponseFullPayloadClientEventData) SetIsError(isError bool) {
	a.IsError = isError
}

func (a *AgentToolResponseFullPayloadClientEventData) SetIsBlocked(isBlocked *bool) {
	a.IsBlocked = isBlocked
}

func (a *AgentToolResponseFullPayloadClientEventData) SetEventId(eventId int) {
	a.EventId = eventId
}

func (a *AgentToolResponseFullPayloadClientEventData) SetIsCalled(isCalled bool) {
	a.IsCalled = isCalled
}

func (a *AgentToolResponseFullPayloadClientEventData) SetFullToolResult(fullToolResult string) {
	a.FullToolResult = fullToolResult
}

func (a *AgentToolResponseFullPayloadClientEventData) SetTruncated(truncated *bool) {
	a.Truncated = truncated
}

func (a *AgentToolResponseFullPayloadClientEventData) SetStatus(status *AgentToolResponseStatus) {
	a.Status = status
}

func (a *AgentToolResponseFullPayloadClientEventData) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a AgentToolResponseFullPayloadClientEventData) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AgentToolResponseFullPayloadClientEventData to string"
	}
	return string(jsonData)
}

func (a *AgentToolResponseFullPayloadClientEventData) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, a); err != nil {
		return err
	}
	type alias AgentToolResponseFullPayloadClientEventData
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*a = AgentToolResponseFullPayloadClientEventData(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	return nil
}

func (a *AgentToolResponseFullPayloadClientEventData) MarshalJSON() ([]byte, error) {
	type embed AgentToolResponseFullPayloadClientEventData
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
