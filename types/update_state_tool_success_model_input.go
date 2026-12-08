package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type UpdateStateToolSuccessModelInput struct {
	Status          *string        `json:"status,omitempty" xml:"status,omitempty"`
	Updates         map[string]any `json:"updates,omitempty"`
	extraProperties map[string]interface{}
}

func (u *UpdateStateToolSuccessModelInput) GetStatus() (value *string) {
	if u == nil {
		return
	}
	return u.Status
}

func (u *UpdateStateToolSuccessModelInput) GetUpdates() (value map[string]any) {
	if u == nil {
		return
	}
	return u.Updates
}

func (u *UpdateStateToolSuccessModelInput) SetStatus(status *string) {
	u.Status = status
}

func (u *UpdateStateToolSuccessModelInput) SetUpdates(updates map[string]any) {
	u.Updates = updates
}

func (u *UpdateStateToolSuccessModelInput) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u UpdateStateToolSuccessModelInput) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateStateToolSuccessModelInput to string"
	}
	return string(jsonData)
}

func (u *UpdateStateToolSuccessModelInput) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateStateToolSuccessModelInput
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateStateToolSuccessModelInput(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u, "result_type")
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	return nil
}

func (u *UpdateStateToolSuccessModelInput) MarshalJSON() ([]byte, error) {
	type embed UpdateStateToolSuccessModelInput
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	return json.Marshal(marshaler)
}
