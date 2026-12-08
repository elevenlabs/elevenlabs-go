package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type MarkActivityReadParams struct {
	extraProperties map[string]interface{}
}

func (m *MarkActivityReadParams) GetExtraProperties() map[string]interface{} {
	if m == nil {
		return nil
	}
	return m.extraProperties
}

func (m MarkActivityReadParams) String() string {
	jsonData, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "error converting struct: MarkActivityReadParams to string"
	}
	return string(jsonData)
}

func (m *MarkActivityReadParams) UnmarshalJSON(data []byte) error {
	type unmarshaler MarkActivityReadParams
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = MarkActivityReadParams(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *m, "smb_tool_type")
	if err != nil {
		return err
	}
	m.extraProperties = extraProperties
	return nil
}

func (m *MarkActivityReadParams) MarshalJSON() ([]byte, error) {
	type embed MarkActivityReadParams
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	return json.Marshal(marshaler)
}
