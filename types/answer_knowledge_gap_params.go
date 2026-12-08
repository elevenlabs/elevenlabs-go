package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type AnswerKnowledgeGapParams struct {
	extraProperties map[string]interface{}
}

func (a *AnswerKnowledgeGapParams) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a AnswerKnowledgeGapParams) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AnswerKnowledgeGapParams to string"
	}
	return string(jsonData)
}

func (a *AnswerKnowledgeGapParams) UnmarshalJSON(data []byte) error {
	type unmarshaler AnswerKnowledgeGapParams
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AnswerKnowledgeGapParams(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a, "smb_tool_type")
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	return nil
}

func (a *AnswerKnowledgeGapParams) MarshalJSON() ([]byte, error) {
	type embed AnswerKnowledgeGapParams
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
