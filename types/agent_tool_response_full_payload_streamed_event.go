package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type AgentToolResponseFullPayloadStreamedEvent struct {
	AgentToolResponseFullPayload *AgentToolResponseFullPayloadClientEventData `json:"agent_tool_response_full_payload" xml:"agent_tool_response_full_payload" required:"true"`
	extraProperties              map[string]interface{}
}

func (a *AgentToolResponseFullPayloadStreamedEvent) GetAgentToolResponseFullPayload() (value *AgentToolResponseFullPayloadClientEventData) {
	if a == nil {
		return
	}
	return a.AgentToolResponseFullPayload
}

func (a *AgentToolResponseFullPayloadStreamedEvent) SetAgentToolResponseFullPayload(agentToolResponseFullPayload *AgentToolResponseFullPayloadClientEventData) {
	a.AgentToolResponseFullPayload = agentToolResponseFullPayload
}

func (a *AgentToolResponseFullPayloadStreamedEvent) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a AgentToolResponseFullPayloadStreamedEvent) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AgentToolResponseFullPayloadStreamedEvent to string"
	}
	return string(jsonData)
}

func (a *AgentToolResponseFullPayloadStreamedEvent) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, a); err != nil {
		return err
	}
	type alias AgentToolResponseFullPayloadStreamedEvent
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*a = AgentToolResponseFullPayloadStreamedEvent(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *a, "type")
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	return nil
}

func (a *AgentToolResponseFullPayloadStreamedEvent) MarshalJSON() ([]byte, error) {
	type embed AgentToolResponseFullPayloadStreamedEvent
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
