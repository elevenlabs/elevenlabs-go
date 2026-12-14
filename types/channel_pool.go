package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// An allowance; each of its channels draws one unit per minute or message.
type ChannelPool struct {
	Channels []UsageChannel `json:"channels" xml:"channels" required:"true"`
	// Minutes for voice pools, messages for chat.
	IncludedUnits float64 `json:"included_units" xml:"included_units" required:"true" min:"0"`
	// Shown per minute or message past the allowance; never billed by us. Null for a hard cap.
	OveragePricePerUnitUsd *float64 `json:"overage_price_per_unit_usd,omitempty" xml:"overage_price_per_unit_usd,omitempty" min:"0"`
	extraProperties        map[string]interface{}
}

func (c *ChannelPool) GetChannels() (value []UsageChannel) {
	if c == nil {
		return
	}
	return c.Channels
}

func (c *ChannelPool) GetIncludedUnits() (value float64) {
	if c == nil {
		return
	}
	return c.IncludedUnits
}

func (c *ChannelPool) GetOveragePricePerUnitUsd() (value *float64) {
	if c == nil {
		return
	}
	return c.OveragePricePerUnitUsd
}

func (c *ChannelPool) SetChannels(channels []UsageChannel) {
	c.Channels = channels
}

func (c *ChannelPool) SetIncludedUnits(includedUnits float64) {
	c.IncludedUnits = includedUnits
}

func (c *ChannelPool) SetOveragePricePerUnitUsd(overagePricePerUnitUsd *float64) {
	c.OveragePricePerUnitUsd = overagePricePerUnitUsd
}

func (c *ChannelPool) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c ChannelPool) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ChannelPool to string"
	}
	return string(jsonData)
}

func (c *ChannelPool) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, c); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	return nil
}

func (c *ChannelPool) MarshalJSON() ([]byte, error) {
	type embed ChannelPool
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
