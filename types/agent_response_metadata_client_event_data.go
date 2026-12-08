package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type AgentResponseMetadataClientEventData struct {
	Metadata        map[string]any `json:"metadata" required:"true"`
	EventId         int            `json:"event_id" xml:"event_id" required:"true"`
	extraProperties map[string]interface{}
}

func (a *AgentResponseMetadataClientEventData) GetMetadata() (value map[string]any) {
	if a == nil {
		return
	}
	return a.Metadata
}

func (a *AgentResponseMetadataClientEventData) GetEventId() (value int) {
	if a == nil {
		return
	}
	return a.EventId
}

func (a *AgentResponseMetadataClientEventData) SetMetadata(metadata map[string]any) {
	a.Metadata = metadata
}

func (a *AgentResponseMetadataClientEventData) SetEventId(eventId int) {
	a.EventId = eventId
}

func (a *AgentResponseMetadataClientEventData) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a AgentResponseMetadataClientEventData) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AgentResponseMetadataClientEventData to string"
	}
	return string(jsonData)
}

func (a *AgentResponseMetadataClientEventData) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, a); err != nil {
		return err
	}
	type alias AgentResponseMetadataClientEventData
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*a = AgentResponseMetadataClientEventData(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	return nil
}

func (a *AgentResponseMetadataClientEventData) MarshalJSON() ([]byte, error) {
	type embed AgentResponseMetadataClientEventData
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
