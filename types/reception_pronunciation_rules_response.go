package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

// The workspace's pronunciation rules, shared by every receptionist and the assistant.
type ReceptionPronunciationRulesResponse struct {
	// The full list of pronunciation rules; sending it replaces the stored list.
	Rules           []*ReceptionPronunciationRule `json:"rules,omitempty" xml:"rules,omitempty" maxItems:"100"`
	extraProperties map[string]interface{}
}

func (r *ReceptionPronunciationRulesResponse) GetRules() (value []*ReceptionPronunciationRule) {
	if r == nil {
		return
	}
	return r.Rules
}

func (r *ReceptionPronunciationRulesResponse) SetRules(rules []*ReceptionPronunciationRule) {
	r.Rules = rules
}

func (r *ReceptionPronunciationRulesResponse) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionPronunciationRulesResponse) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionPronunciationRulesResponse to string"
	}
	return string(jsonData)
}

func (r *ReceptionPronunciationRulesResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ReceptionPronunciationRulesResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*r = ReceptionPronunciationRulesResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ReceptionPronunciationRulesResponse) MarshalJSON() ([]byte, error) {
	type embed ReceptionPronunciationRulesResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
