package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TextBlock struct {
	Value           string `json:"value" xml:"value" required:"true" maxLength:"10000"`
	extraProperties map[string]interface{}
}

func (t *TextBlock) GetValue() (value string) {
	if t == nil {
		return
	}
	return t.Value
}

func (t *TextBlock) SetValue(value string) {
	t.Value = value
}

func (t *TextBlock) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TextBlock) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TextBlock to string"
	}
	return string(jsonData)
}

func (t *TextBlock) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TextBlock
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TextBlock(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TextBlock) MarshalJSON() ([]byte, error) {
	type embed TextBlock
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
