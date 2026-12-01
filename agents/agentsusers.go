package agents

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type FindAgentsUserByIdentityRequestModel struct {
	// Namespace of the identity, e.g. `external` for the `user_id` a conversation initiation webhook or API request gave, or `email`.
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// Value of the identity.
	Value string `json:"value" xml:"value" required:"true" minLength:"1"`
}

func (f *FindAgentsUserByIdentityRequestModel) GetNamespace() (value *string) {
	if f == nil {
		return
	}
	return f.Namespace
}

func (f *FindAgentsUserByIdentityRequestModel) GetValue() (value string) {
	if f == nil {
		return
	}
	return f.Value
}

func (f *FindAgentsUserByIdentityRequestModel) SetNamespace(namespace *string) {
	f.Namespace = namespace
}

func (f *FindAgentsUserByIdentityRequestModel) SetValue(value string) {
	f.Value = value
}

func (f *FindAgentsUserByIdentityRequestModel) GetExtraProperties() map[string]interface{} {
	return nil
}

func (f FindAgentsUserByIdentityRequestModel) String() string {
	jsonData, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return "error converting struct: FindAgentsUserByIdentityRequestModel to string"
	}
	return string(jsonData)
}

func (f *FindAgentsUserByIdentityRequestModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, f); err != nil {
		return err
	}
	type alias FindAgentsUserByIdentityRequestModel
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*f = FindAgentsUserByIdentityRequestModel(tmp)
	return nil
}

func (f *FindAgentsUserByIdentityRequestModel) MarshalJSON() ([]byte, error) {
	type embed FindAgentsUserByIdentityRequestModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	return json.Marshal(marshaler)
}
