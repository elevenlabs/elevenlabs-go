package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type UpdateStateToolErrorModelInput struct {
	Status          *string `json:"status,omitempty" xml:"status,omitempty"`
	Error           string  `json:"error" xml:"error" required:"true"`
	extraProperties map[string]interface{}
}

func (u *UpdateStateToolErrorModelInput) GetStatus() (value *string) {
	if u == nil {
		return
	}
	return u.Status
}

func (u *UpdateStateToolErrorModelInput) GetError() (value string) {
	if u == nil {
		return
	}
	return u.Error
}

func (u *UpdateStateToolErrorModelInput) SetStatus(status *string) {
	u.Status = status
}

func (u *UpdateStateToolErrorModelInput) SetError(error string) {
	u.Error = error
}

func (u *UpdateStateToolErrorModelInput) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u UpdateStateToolErrorModelInput) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateStateToolErrorModelInput to string"
	}
	return string(jsonData)
}

func (u *UpdateStateToolErrorModelInput) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, u); err != nil {
		return err
	}
	type alias UpdateStateToolErrorModelInput
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*u = UpdateStateToolErrorModelInput(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *u, "result_type")
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	return nil
}

func (u *UpdateStateToolErrorModelInput) MarshalJSON() ([]byte, error) {
	type embed UpdateStateToolErrorModelInput
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	return json.Marshal(marshaler)
}
