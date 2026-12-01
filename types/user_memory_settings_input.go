package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

// Whether an agent remembers its end users, and how much of it it carries.
type UserMemorySettingsInput struct {
	// Whether this agent reads and writes what it remembers about its users. User memories are for business or professional use only, and their use is covered by the ElevenLabs Data Processing Addendum. Each agent remembers its users apart: no agent reads what another learned. Memories are built from the agent's stored conversations, so a value its conversation history redaction removes is never remembered. Keeping special category data in memories requires a lawful basis and the notices and consents the DPA and the ElevenAgent Terms require; health data also requires a HIPAA BAA that permits processing it. Tell end users that the agent remembers them across conversations and give them a way to opt out; erase a user's memories with the Erase User Memory endpoint.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// How much of a user's history an agent carries into the prompt.
	Scale *UserMemoryScale `json:"scale,omitempty" xml:"scale,omitempty"`
	// Which end users an agent feature recognizes. Each feature that acts for an end
	// user embeds its own, with its own default.
	IdentityPolicy  *IdentityPolicyInput `json:"identity_policy,omitempty" xml:"identity_policy,omitempty"`
	extraProperties map[string]interface{}
}

func (u *UserMemorySettingsInput) GetEnabled() (value *bool) {
	if u == nil {
		return
	}
	return u.Enabled
}

func (u *UserMemorySettingsInput) GetScale() (value *UserMemoryScale) {
	if u == nil {
		return
	}
	return u.Scale
}

func (u *UserMemorySettingsInput) GetIdentityPolicy() (value *IdentityPolicyInput) {
	if u == nil {
		return
	}
	return u.IdentityPolicy
}

func (u *UserMemorySettingsInput) SetEnabled(enabled *bool) {
	u.Enabled = enabled
}

func (u *UserMemorySettingsInput) SetScale(scale *UserMemoryScale) {
	u.Scale = scale
}

func (u *UserMemorySettingsInput) SetIdentityPolicy(identityPolicy *IdentityPolicyInput) {
	u.IdentityPolicy = identityPolicy
}

func (u *UserMemorySettingsInput) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u UserMemorySettingsInput) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UserMemorySettingsInput to string"
	}
	return string(jsonData)
}

func (u *UserMemorySettingsInput) UnmarshalJSON(data []byte) error {
	type unmarshaler UserMemorySettingsInput
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UserMemorySettingsInput(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	return nil
}

func (u *UserMemorySettingsInput) MarshalJSON() ([]byte, error) {
	type embed UserMemorySettingsInput
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	return json.Marshal(marshaler)
}
