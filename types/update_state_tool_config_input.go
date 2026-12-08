package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

// Allows the agent to update the conversation state (e.g. dynamic variables)
// using user-defined expressions.
type UpdateStateToolConfigInput struct {
	// List of state updates to apply.
	Updates         []*StateUpdateInput `json:"updates" xml:"updates" required:"true" maxItems:"50"`
	extraProperties map[string]interface{}
}

func (u *UpdateStateToolConfigInput) GetUpdates() (value []*StateUpdateInput) {
	if u == nil {
		return
	}
	return u.Updates
}

func (u *UpdateStateToolConfigInput) SetUpdates(updates []*StateUpdateInput) {
	u.Updates = updates
}

func (u *UpdateStateToolConfigInput) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u UpdateStateToolConfigInput) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateStateToolConfigInput to string"
	}
	return string(jsonData)
}

func (u *UpdateStateToolConfigInput) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateStateToolConfigInput
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateStateToolConfigInput(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u, "system_tool_type")
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	return nil
}

func (u *UpdateStateToolConfigInput) MarshalJSON() ([]byte, error) {
	type embed UpdateStateToolConfigInput
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	return json.Marshal(marshaler)
}
