package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerChannelPoolCounter struct {
	Channels []UsageChannel `json:"channels" xml:"channels" required:"true"`
	// Minutes, or messages for chat.
	UnitsUsed       float64 `json:"units_used" xml:"units_used" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ResellerChannelPoolCounter) GetChannels() (value []UsageChannel) {
	if r == nil {
		return
	}
	return r.Channels
}

func (r *ResellerChannelPoolCounter) GetUnitsUsed() (value float64) {
	if r == nil {
		return
	}
	return r.UnitsUsed
}

func (r *ResellerChannelPoolCounter) SetChannels(channels []UsageChannel) {
	r.Channels = channels
}

func (r *ResellerChannelPoolCounter) SetUnitsUsed(unitsUsed float64) {
	r.UnitsUsed = unitsUsed
}

func (r *ResellerChannelPoolCounter) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerChannelPoolCounter) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerChannelPoolCounter to string"
	}
	return string(jsonData)
}

func (r *ResellerChannelPoolCounter) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ResellerChannelPoolCounter
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ResellerChannelPoolCounter(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ResellerChannelPoolCounter) MarshalJSON() ([]byte, error) {
	type embed ResellerChannelPoolCounter
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
