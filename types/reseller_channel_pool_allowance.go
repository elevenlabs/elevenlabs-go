package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerChannelPoolAllowance struct {
	Channels []UsageChannel `json:"channels" xml:"channels" required:"true"`
	// Minutes, or messages for chat.
	IncludedUnits   float64 `json:"included_units" xml:"included_units" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ResellerChannelPoolAllowance) GetChannels() (value []UsageChannel) {
	if r == nil {
		return
	}
	return r.Channels
}

func (r *ResellerChannelPoolAllowance) GetIncludedUnits() (value float64) {
	if r == nil {
		return
	}
	return r.IncludedUnits
}

func (r *ResellerChannelPoolAllowance) SetChannels(channels []UsageChannel) {
	r.Channels = channels
}

func (r *ResellerChannelPoolAllowance) SetIncludedUnits(includedUnits float64) {
	r.IncludedUnits = includedUnits
}

func (r *ResellerChannelPoolAllowance) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerChannelPoolAllowance) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerChannelPoolAllowance to string"
	}
	return string(jsonData)
}

func (r *ResellerChannelPoolAllowance) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ResellerChannelPoolAllowance
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ResellerChannelPoolAllowance(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ResellerChannelPoolAllowance) MarshalJSON() ([]byte, error) {
	type embed ResellerChannelPoolAllowance
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
