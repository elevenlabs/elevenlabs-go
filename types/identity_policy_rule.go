package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// Recognizes an end user the conversation established by `verification_method`.
//
// Fields a rule gains later narrow what it matches and default to matching
// anything, so a stored rule keeps its meaning.
type IdentityPolicyRule struct {
	VerificationMethod IdentityVerificationMethod `json:"verification_method" xml:"verification_method" required:"true"`
	extraProperties    map[string]interface{}
}

func (i *IdentityPolicyRule) GetVerificationMethod() (value IdentityVerificationMethod) {
	if i == nil {
		return
	}
	return i.VerificationMethod
}

func (i *IdentityPolicyRule) SetVerificationMethod(verificationMethod IdentityVerificationMethod) {
	i.VerificationMethod = verificationMethod
}

func (i *IdentityPolicyRule) GetExtraProperties() map[string]interface{} {
	if i == nil {
		return nil
	}
	return i.extraProperties
}

func (i IdentityPolicyRule) String() string {
	jsonData, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return "error converting struct: IdentityPolicyRule to string"
	}
	return string(jsonData)
}

func (i *IdentityPolicyRule) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, i); err != nil {
		return err
	}
	type alias IdentityPolicyRule
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*i = IdentityPolicyRule(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *i)
	if err != nil {
		return err
	}
	i.extraProperties = extraProperties
	return nil
}

func (i *IdentityPolicyRule) MarshalJSON() ([]byte, error) {
	type embed IdentityPolicyRule
	var marshaler = struct {
		embed
	}{
		embed: embed(*i),
	}
	return json.Marshal(marshaler)
}
