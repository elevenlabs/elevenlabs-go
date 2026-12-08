package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type UpdateStateToolSuccessModelOutput struct {
	resultType      string
	status          string
	Updates         map[string]any `json:"updates" required:"true"`
	extraProperties map[string]interface{}
}

func (u *UpdateStateToolSuccessModelOutput) GetUpdates() (value map[string]any) {
	if u == nil {
		return
	}
	return u.Updates
}

func (u *UpdateStateToolSuccessModelOutput) SetUpdates(updates map[string]any) {
	u.Updates = updates
}

func (u *UpdateStateToolSuccessModelOutput) ResultType() string {
	return u.resultType
}

func (u *UpdateStateToolSuccessModelOutput) Status() string {
	return u.status
}

func (u *UpdateStateToolSuccessModelOutput) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u UpdateStateToolSuccessModelOutput) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateStateToolSuccessModelOutput to string"
	}
	return string(jsonData)
}

func (u *UpdateStateToolSuccessModelOutput) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, u); err != nil {
		return err
	}
	type alias UpdateStateToolSuccessModelOutput
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*u = UpdateStateToolSuccessModelOutput(tmp)
	var literals struct {
		ResultType *string `json:"result_type"`
		Status     *string `json:"status"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.ResultType != nil && *literals.ResultType != "update_state_success" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", u, "update_state_success", *literals.ResultType)
	}
	if literals.Status != nil && *literals.Status != "success" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", u, "success", *literals.Status)
	}
	u.resultType = "update_state_success"
	u.status = "success"
	extraProperties, err := internal.ExtractExtraProperties(data, *u, "result_type", "status")
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	return nil
}

func (u *UpdateStateToolSuccessModelOutput) MarshalJSON() ([]byte, error) {
	type embed UpdateStateToolSuccessModelOutput
	var marshaler = struct {
		embed
		ResultType string `json:"result_type"`
		Status     string `json:"status"`
	}{
		embed:      embed(*u),
		ResultType: "update_state_success",
		Status:     "success",
	}
	return json.Marshal(marshaler)
}
