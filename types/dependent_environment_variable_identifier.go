package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type DependentEnvironmentVariableIdentifier struct {
	Id              string `json:"id" xml:"id" required:"true"`
	Label           string `json:"label" xml:"label" required:"true"`
	extraProperties map[string]interface{}
}

func (d *DependentEnvironmentVariableIdentifier) GetId() (value string) {
	if d == nil {
		return
	}
	return d.Id
}

func (d *DependentEnvironmentVariableIdentifier) GetLabel() (value string) {
	if d == nil {
		return
	}
	return d.Label
}

func (d *DependentEnvironmentVariableIdentifier) SetId(id string) {
	d.Id = id
}

func (d *DependentEnvironmentVariableIdentifier) SetLabel(label string) {
	d.Label = label
}

func (d *DependentEnvironmentVariableIdentifier) GetExtraProperties() map[string]interface{} {
	if d == nil {
		return nil
	}
	return d.extraProperties
}

func (d DependentEnvironmentVariableIdentifier) String() string {
	jsonData, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return "error converting struct: DependentEnvironmentVariableIdentifier to string"
	}
	return string(jsonData)
}

func (d *DependentEnvironmentVariableIdentifier) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, d); err != nil {
		return err
	}
	type alias DependentEnvironmentVariableIdentifier
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*d = DependentEnvironmentVariableIdentifier(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *d)
	if err != nil {
		return err
	}
	d.extraProperties = extraProperties
	return nil
}

func (d *DependentEnvironmentVariableIdentifier) MarshalJSON() ([]byte, error) {
	type embed DependentEnvironmentVariableIdentifier
	var marshaler = struct {
		embed
	}{
		embed: embed(*d),
	}
	return json.Marshal(marshaler)
}
