package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type AgentResponseMetadataStreamedEvent struct {
	AgentResponseMetadataEvent *AgentResponseMetadataClientEventData `json:"agent_response_metadata_event" xml:"agent_response_metadata_event" required:"true"`
	extraProperties            map[string]interface{}
}

func (a *AgentResponseMetadataStreamedEvent) GetAgentResponseMetadataEvent() (value *AgentResponseMetadataClientEventData) {
	if a == nil {
		return
	}
	return a.AgentResponseMetadataEvent
}

func (a *AgentResponseMetadataStreamedEvent) SetAgentResponseMetadataEvent(agentResponseMetadataEvent *AgentResponseMetadataClientEventData) {
	a.AgentResponseMetadataEvent = agentResponseMetadataEvent
}

func (a *AgentResponseMetadataStreamedEvent) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a AgentResponseMetadataStreamedEvent) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AgentResponseMetadataStreamedEvent to string"
	}
	return string(jsonData)
}

func (a *AgentResponseMetadataStreamedEvent) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, a); err != nil {
		return err
	}
	type alias AgentResponseMetadataStreamedEvent
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*a = AgentResponseMetadataStreamedEvent(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *a, "type")
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	return nil
}

func (a *AgentResponseMetadataStreamedEvent) MarshalJSON() ([]byte, error) {
	type embed AgentResponseMetadataStreamedEvent
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
