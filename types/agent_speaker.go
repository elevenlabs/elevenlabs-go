package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type AgentSpeaker struct {
	AgentSpeakerEvent *AgentSpeakerAgentSpeakerEvent `json:"agent_speaker_event" xml:"agent_speaker_event" required:"true"`
	Type              *string                        `json:"type,omitempty" xml:"type,omitempty"`
	extraProperties   map[string]interface{}
}

func (a *AgentSpeaker) GetAgentSpeakerEvent() (value *AgentSpeakerAgentSpeakerEvent) {
	if a == nil {
		return
	}
	return a.AgentSpeakerEvent
}

func (a *AgentSpeaker) GetType() (value *string) {
	if a == nil {
		return
	}
	return a.Type
}

func (a *AgentSpeaker) SetAgentSpeakerEvent(agentSpeakerEvent *AgentSpeakerAgentSpeakerEvent) {
	a.AgentSpeakerEvent = agentSpeakerEvent
}

func (a *AgentSpeaker) SetType(type_ *string) {
	a.Type = type_
}

func (a *AgentSpeaker) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a AgentSpeaker) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AgentSpeaker to string"
	}
	return string(jsonData)
}

func (a *AgentSpeaker) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, a); err != nil {
		return err
	}
	type alias AgentSpeaker
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*a = AgentSpeaker(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	return nil
}

func (a *AgentSpeaker) MarshalJSON() ([]byte, error) {
	type embed AgentSpeaker
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
