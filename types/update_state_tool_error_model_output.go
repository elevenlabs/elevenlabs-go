package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type UpdateStateToolErrorModelOutput struct {
	resultType      string
	status          string
	Error           string `json:"error" xml:"error" required:"true"`
	extraProperties map[string]interface{}
}

func (u *UpdateStateToolErrorModelOutput) GetError() (value string) {
	if u == nil {
		return
	}
	return u.Error
}

func (u *UpdateStateToolErrorModelOutput) SetError(error string) {
	u.Error = error
}

func (u *UpdateStateToolErrorModelOutput) ResultType() string {
	return u.resultType
}

func (u *UpdateStateToolErrorModelOutput) Status() string {
	return u.status
}

func (u *UpdateStateToolErrorModelOutput) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u UpdateStateToolErrorModelOutput) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateStateToolErrorModelOutput to string"
	}
	return string(jsonData)
}

func (u *UpdateStateToolErrorModelOutput) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, u); err != nil {
		return err
	}
	type alias UpdateStateToolErrorModelOutput
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*u = UpdateStateToolErrorModelOutput(tmp)
	var literals struct {
		ResultType *string `json:"result_type"`
		Status     *string `json:"status"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.ResultType != nil && *literals.ResultType != "update_state_error" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", u, "update_state_error", *literals.ResultType)
	}
	if literals.Status != nil && *literals.Status != "error" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", u, "error", *literals.Status)
	}
	u.resultType = "update_state_error"
	u.status = "error"
	extraProperties, err := internal.ExtractExtraProperties(data, *u, "result_type", "status")
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	return nil
}

func (u *UpdateStateToolErrorModelOutput) MarshalJSON() ([]byte, error) {
	type embed UpdateStateToolErrorModelOutput
	var marshaler = struct {
		embed
		ResultType string `json:"result_type"`
		Status     string `json:"status"`
	}{
		embed:      embed(*u),
		ResultType: "update_state_error",
		Status:     "error",
	}
	return json.Marshal(marshaler)
}
