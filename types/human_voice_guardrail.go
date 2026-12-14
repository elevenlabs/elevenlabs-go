package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

// Flags caller audio as human. There is no configurable trigger action.
type HumanVoiceGuardrail struct {
	IsEnabled       *bool `json:"is_enabled,omitempty" xml:"is_enabled,omitempty"`
	extraProperties map[string]interface{}
}

func (h *HumanVoiceGuardrail) GetIsEnabled() (value *bool) {
	if h == nil {
		return
	}
	return h.IsEnabled
}

func (h *HumanVoiceGuardrail) SetIsEnabled(isEnabled *bool) {
	h.IsEnabled = isEnabled
}

func (h *HumanVoiceGuardrail) GetExtraProperties() map[string]interface{} {
	if h == nil {
		return nil
	}
	return h.extraProperties
}

func (h HumanVoiceGuardrail) String() string {
	jsonData, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return "error converting struct: HumanVoiceGuardrail to string"
	}
	return string(jsonData)
}

func (h *HumanVoiceGuardrail) UnmarshalJSON(data []byte) error {
	type unmarshaler HumanVoiceGuardrail
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*h = HumanVoiceGuardrail(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *h)
	if err != nil {
		return err
	}
	h.extraProperties = extraProperties
	return nil
}

func (h *HumanVoiceGuardrail) MarshalJSON() ([]byte, error) {
	type embed HumanVoiceGuardrail
	var marshaler = struct {
		embed
	}{
		embed: embed(*h),
	}
	return json.Marshal(marshaler)
}
