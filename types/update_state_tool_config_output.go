package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// Allows the agent to update the conversation state (e.g. dynamic variables)
// using user-defined expressions.
type UpdateStateToolConfigOutput struct {
	systemToolType string
	// List of state updates to apply.
	Updates         []*StateUpdateOutput `json:"updates" xml:"updates" required:"true" maxItems:"50"`
	extraProperties map[string]interface{}
}

func (u *UpdateStateToolConfigOutput) GetUpdates() (value []*StateUpdateOutput) {
	if u == nil {
		return
	}
	return u.Updates
}

func (u *UpdateStateToolConfigOutput) SetUpdates(updates []*StateUpdateOutput) {
	u.Updates = updates
}

func (u *UpdateStateToolConfigOutput) SystemToolType() string {
	return u.systemToolType
}

func (u *UpdateStateToolConfigOutput) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u UpdateStateToolConfigOutput) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateStateToolConfigOutput to string"
	}
	return string(jsonData)
}

func (u *UpdateStateToolConfigOutput) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, u); err != nil {
		return err
	}
	type alias UpdateStateToolConfigOutput
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*u = UpdateStateToolConfigOutput(tmp)
	var literals struct {
		SystemToolType *string `json:"system_tool_type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.SystemToolType != nil && *literals.SystemToolType != "update_state" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", u, "update_state", *literals.SystemToolType)
	}
	u.systemToolType = "update_state"
	extraProperties, err := internal.ExtractExtraProperties(data, *u, "system_tool_type")
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	return nil
}

func (u *UpdateStateToolConfigOutput) MarshalJSON() ([]byte, error) {
	type embed UpdateStateToolConfigOutput
	var marshaler = struct {
		embed
		SystemToolType string `json:"system_tool_type"`
	}{
		embed:          embed(*u),
		SystemToolType: "update_state",
	}
	return json.Marshal(marshaler)
}
