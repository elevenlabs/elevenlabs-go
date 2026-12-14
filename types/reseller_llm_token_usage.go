package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerLlmTokenUsage struct {
	ChargeType LlmChargeType `json:"charge_type" xml:"charge_type" required:"true"`
	// Tokens, summed across models.
	Quantity        float64 `json:"quantity" xml:"quantity" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ResellerLlmTokenUsage) GetChargeType() (value LlmChargeType) {
	if r == nil {
		return
	}
	return r.ChargeType
}

func (r *ResellerLlmTokenUsage) GetQuantity() (value float64) {
	if r == nil {
		return
	}
	return r.Quantity
}

func (r *ResellerLlmTokenUsage) SetChargeType(chargeType LlmChargeType) {
	r.ChargeType = chargeType
}

func (r *ResellerLlmTokenUsage) SetQuantity(quantity float64) {
	r.Quantity = quantity
}

func (r *ResellerLlmTokenUsage) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerLlmTokenUsage) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerLlmTokenUsage to string"
	}
	return string(jsonData)
}

func (r *ResellerLlmTokenUsage) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ResellerLlmTokenUsage
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ResellerLlmTokenUsage(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ResellerLlmTokenUsage) MarshalJSON() ([]byte, error) {
	type embed ResellerLlmTokenUsage
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
