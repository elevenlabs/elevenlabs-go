package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

// Flags caller audio as synthetic. There is no configurable trigger action.
type SyntheticVoiceGuardrail struct {
	IsEnabled       *bool `json:"is_enabled,omitempty" xml:"is_enabled,omitempty"`
	extraProperties map[string]interface{}
}

func (s *SyntheticVoiceGuardrail) GetIsEnabled() (value *bool) {
	if s == nil {
		return
	}
	return s.IsEnabled
}

func (s *SyntheticVoiceGuardrail) SetIsEnabled(isEnabled *bool) {
	s.IsEnabled = isEnabled
}

func (s *SyntheticVoiceGuardrail) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s SyntheticVoiceGuardrail) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SyntheticVoiceGuardrail to string"
	}
	return string(jsonData)
}

func (s *SyntheticVoiceGuardrail) UnmarshalJSON(data []byte) error {
	type unmarshaler SyntheticVoiceGuardrail
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SyntheticVoiceGuardrail(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	return nil
}

func (s *SyntheticVoiceGuardrail) MarshalJSON() ([]byte, error) {
	type embed SyntheticVoiceGuardrail
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	return json.Marshal(marshaler)
}
