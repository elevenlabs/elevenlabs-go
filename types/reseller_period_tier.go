package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerPeriodTier struct {
	TierId   string `json:"tier_id" xml:"tier_id" required:"true"`
	TierName string `json:"tier_name" xml:"tier_name" required:"true"`
	// Credits the shared pool granted, rollover included; null on a per-channel tier.
	Credits *float64 `json:"credits" xml:"credits" required:"true"`
	// Allowances per channel; empty on a shared-pool tier.
	ChannelPools    []*ResellerChannelPoolAllowance `json:"channel_pools" xml:"channel_pools" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ResellerPeriodTier) GetTierId() (value string) {
	if r == nil {
		return
	}
	return r.TierId
}

func (r *ResellerPeriodTier) GetTierName() (value string) {
	if r == nil {
		return
	}
	return r.TierName
}

func (r *ResellerPeriodTier) GetCredits() (value *float64) {
	if r == nil {
		return
	}
	return r.Credits
}

func (r *ResellerPeriodTier) GetChannelPools() (value []*ResellerChannelPoolAllowance) {
	if r == nil {
		return
	}
	return r.ChannelPools
}

func (r *ResellerPeriodTier) SetTierId(tierId string) {
	r.TierId = tierId
}

func (r *ResellerPeriodTier) SetTierName(tierName string) {
	r.TierName = tierName
}

func (r *ResellerPeriodTier) SetCredits(credits *float64) {
	r.Credits = credits
}

func (r *ResellerPeriodTier) SetChannelPools(channelPools []*ResellerChannelPoolAllowance) {
	r.ChannelPools = channelPools
}

func (r *ResellerPeriodTier) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerPeriodTier) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerPeriodTier to string"
	}
	return string(jsonData)
}

func (r *ResellerPeriodTier) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, r); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ResellerPeriodTier) MarshalJSON() ([]byte, error) {
	type embed ResellerPeriodTier
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
