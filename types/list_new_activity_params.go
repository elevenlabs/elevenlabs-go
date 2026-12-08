package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type ListNewActivityParams struct {
	extraProperties map[string]interface{}
}

func (l *ListNewActivityParams) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l ListNewActivityParams) String() string {
	jsonData, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return "error converting struct: ListNewActivityParams to string"
	}
	return string(jsonData)
}

func (l *ListNewActivityParams) UnmarshalJSON(data []byte) error {
	type unmarshaler ListNewActivityParams
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListNewActivityParams(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l, "smb_tool_type")
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	return nil
}

func (l *ListNewActivityParams) MarshalJSON() ([]byte, error) {
	type embed ListNewActivityParams
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	return json.Marshal(marshaler)
}
