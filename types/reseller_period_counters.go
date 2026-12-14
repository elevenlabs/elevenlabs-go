package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerPeriodCounters struct {
	// Null on a per-channel tier.
	CreditsUsed *float64 `json:"credits_used" xml:"credits_used" required:"true"`
	// Credits past the allowance billed as overage; null on a per-channel tier.
	OverageCredits  *float64                      `json:"overage_credits" xml:"overage_credits" required:"true"`
	ChannelPools    []*ResellerChannelPoolCounter `json:"channel_pools" xml:"channel_pools" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ResellerPeriodCounters) GetCreditsUsed() (value *float64) {
	if r == nil {
		return
	}
	return r.CreditsUsed
}

func (r *ResellerPeriodCounters) GetOverageCredits() (value *float64) {
	if r == nil {
		return
	}
	return r.OverageCredits
}

func (r *ResellerPeriodCounters) GetChannelPools() (value []*ResellerChannelPoolCounter) {
	if r == nil {
		return
	}
	return r.ChannelPools
}

func (r *ResellerPeriodCounters) SetCreditsUsed(creditsUsed *float64) {
	r.CreditsUsed = creditsUsed
}

func (r *ResellerPeriodCounters) SetOverageCredits(overageCredits *float64) {
	r.OverageCredits = overageCredits
}

func (r *ResellerPeriodCounters) SetChannelPools(channelPools []*ResellerChannelPoolCounter) {
	r.ChannelPools = channelPools
}

func (r *ResellerPeriodCounters) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerPeriodCounters) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerPeriodCounters to string"
	}
	return string(jsonData)
}

func (r *ResellerPeriodCounters) UnmarshalJSON(data []byte) error {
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

func (r *ResellerPeriodCounters) MarshalJSON() ([]byte, error) {
	type embed ResellerPeriodCounters
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
