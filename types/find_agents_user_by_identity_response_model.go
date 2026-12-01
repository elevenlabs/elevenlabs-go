package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type FindAgentsUserByIdentityResponseModel struct {
	// ID of the end user the identity belongs to.
	UserId string `json:"user_id" xml:"user_id" required:"true"`
	// ID of the identity.
	IdentityId      string `json:"identity_id" xml:"identity_id" required:"true"`
	extraProperties map[string]interface{}
}

func (f *FindAgentsUserByIdentityResponseModel) GetUserId() (value string) {
	if f == nil {
		return
	}
	return f.UserId
}

func (f *FindAgentsUserByIdentityResponseModel) GetIdentityId() (value string) {
	if f == nil {
		return
	}
	return f.IdentityId
}

func (f *FindAgentsUserByIdentityResponseModel) SetUserId(userId string) {
	f.UserId = userId
}

func (f *FindAgentsUserByIdentityResponseModel) SetIdentityId(identityId string) {
	f.IdentityId = identityId
}

func (f *FindAgentsUserByIdentityResponseModel) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f FindAgentsUserByIdentityResponseModel) String() string {
	jsonData, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return "error converting struct: FindAgentsUserByIdentityResponseModel to string"
	}
	return string(jsonData)
}

func (f *FindAgentsUserByIdentityResponseModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, f); err != nil {
		return err
	}
	type alias FindAgentsUserByIdentityResponseModel
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*f = FindAgentsUserByIdentityResponseModel(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	return nil
}

func (f *FindAgentsUserByIdentityResponseModel) MarshalJSON() ([]byte, error) {
	type embed FindAgentsUserByIdentityResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	return json.Marshal(marshaler)
}
