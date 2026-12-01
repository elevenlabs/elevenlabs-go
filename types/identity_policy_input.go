package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

// Which end users an agent feature recognizes. Each feature that acts for an end
// user embeds its own, with its own default.
type IdentityPolicyInput struct {
	// The end user is recognized when any rule matches. `workspace_asserted`: ids your backend sends through the API, your webhooks or your own app. `challenge_verified`: identities the user proved through a challenge. `provider_asserted`: platform-provided ids, the account a user messages from as the platform (Slack, WhatsApp, Telegram) reports it; ElevenLabs does not verify who uses the account. `unverified`: identities nobody verified, such as a caller's phone number, which can be spoofed.
	Rules           []*IdentityPolicyRule `json:"rules" xml:"rules" required:"true" minItems:"1"`
	extraProperties map[string]interface{}
}

func (i *IdentityPolicyInput) GetRules() (value []*IdentityPolicyRule) {
	if i == nil {
		return
	}
	return i.Rules
}

func (i *IdentityPolicyInput) SetRules(rules []*IdentityPolicyRule) {
	i.Rules = rules
}

func (i *IdentityPolicyInput) GetExtraProperties() map[string]interface{} {
	if i == nil {
		return nil
	}
	return i.extraProperties
}

func (i IdentityPolicyInput) String() string {
	jsonData, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return "error converting struct: IdentityPolicyInput to string"
	}
	return string(jsonData)
}

func (i *IdentityPolicyInput) UnmarshalJSON(data []byte) error {
	type unmarshaler IdentityPolicyInput
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*i = IdentityPolicyInput(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *i)
	if err != nil {
		return err
	}
	i.extraProperties = extraProperties
	return nil
}

func (i *IdentityPolicyInput) MarshalJSON() ([]byte, error) {
	type embed IdentityPolicyInput
	var marshaler = struct {
		embed
	}{
		embed: embed(*i),
	}
	return json.Marshal(marshaler)
}
