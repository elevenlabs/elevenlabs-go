package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerChannelUsage struct {
	Channel UsageChannel `json:"channel" xml:"channel" required:"true"`
	// Minutes, or messages for chat_message.
	Quantity        float64 `json:"quantity" xml:"quantity" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ResellerChannelUsage) GetChannel() (value UsageChannel) {
	if r == nil {
		return
	}
	return r.Channel
}

func (r *ResellerChannelUsage) GetQuantity() (value float64) {
	if r == nil {
		return
	}
	return r.Quantity
}

func (r *ResellerChannelUsage) SetChannel(channel UsageChannel) {
	r.Channel = channel
}

func (r *ResellerChannelUsage) SetQuantity(quantity float64) {
	r.Quantity = quantity
}

func (r *ResellerChannelUsage) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerChannelUsage) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerChannelUsage to string"
	}
	return string(jsonData)
}

func (r *ResellerChannelUsage) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ResellerChannelUsage
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ResellerChannelUsage(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ResellerChannelUsage) MarshalJSON() ([]byte, error) {
	type embed ResellerChannelUsage
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
