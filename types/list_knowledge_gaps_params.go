package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type ListKnowledgeGapsParams struct {
	extraProperties map[string]interface{}
}

func (l *ListKnowledgeGapsParams) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l ListKnowledgeGapsParams) String() string {
	jsonData, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return "error converting struct: ListKnowledgeGapsParams to string"
	}
	return string(jsonData)
}

func (l *ListKnowledgeGapsParams) UnmarshalJSON(data []byte) error {
	type unmarshaler ListKnowledgeGapsParams
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListKnowledgeGapsParams(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l, "smb_tool_type")
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	return nil
}

func (l *ListKnowledgeGapsParams) MarshalJSON() ([]byte, error) {
	type embed ListKnowledgeGapsParams
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	return json.Marshal(marshaler)
}
