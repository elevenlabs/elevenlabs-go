package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type AddLeadsResponse struct {
	Campaign *CampaignResponse `json:"campaign" xml:"campaign" required:"true"`
	// Recipients the campaign didn't have yet.
	Added           int `json:"added" xml:"added" required:"true"`
	extraProperties map[string]interface{}
}

func (a *AddLeadsResponse) GetCampaign() (value *CampaignResponse) {
	if a == nil {
		return
	}
	return a.Campaign
}

func (a *AddLeadsResponse) GetAdded() (value int) {
	if a == nil {
		return
	}
	return a.Added
}

func (a *AddLeadsResponse) SetCampaign(campaign *CampaignResponse) {
	a.Campaign = campaign
}

func (a *AddLeadsResponse) SetAdded(added int) {
	a.Added = added
}

func (a *AddLeadsResponse) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a AddLeadsResponse) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AddLeadsResponse to string"
	}
	return string(jsonData)
}

func (a *AddLeadsResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, a); err != nil {
		return err
	}
	type alias AddLeadsResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*a = AddLeadsResponse(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	return nil
}

func (a *AddLeadsResponse) MarshalJSON() ([]byte, error) {
	type embed AddLeadsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
