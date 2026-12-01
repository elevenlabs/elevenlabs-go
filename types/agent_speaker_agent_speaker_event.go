package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type AgentSpeakerAgentSpeakerEvent struct {
	VoiceId         string `json:"voice_id" xml:"voice_id" required:"true"`
	EventId         int    `json:"event_id" xml:"event_id" required:"true"`
	extraProperties map[string]interface{}
}

func (a *AgentSpeakerAgentSpeakerEvent) GetVoiceId() (value string) {
	if a == nil {
		return
	}
	return a.VoiceId
}

func (a *AgentSpeakerAgentSpeakerEvent) GetEventId() (value int) {
	if a == nil {
		return
	}
	return a.EventId
}

func (a *AgentSpeakerAgentSpeakerEvent) SetVoiceId(voiceId string) {
	a.VoiceId = voiceId
}

func (a *AgentSpeakerAgentSpeakerEvent) SetEventId(eventId int) {
	a.EventId = eventId
}

func (a *AgentSpeakerAgentSpeakerEvent) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a AgentSpeakerAgentSpeakerEvent) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AgentSpeakerAgentSpeakerEvent to string"
	}
	return string(jsonData)
}

func (a *AgentSpeakerAgentSpeakerEvent) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, a); err != nil {
		return err
	}
	type alias AgentSpeakerAgentSpeakerEvent
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*a = AgentSpeakerAgentSpeakerEvent(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	return nil
}

func (a *AgentSpeakerAgentSpeakerEvent) MarshalJSON() ([]byte, error) {
	type embed AgentSpeakerAgentSpeakerEvent
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
