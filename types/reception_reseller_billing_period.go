package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionResellerBillingPeriod struct {
	BillingCycleId string `json:"billing_cycle_id" xml:"billing_cycle_id" required:"true"`
	// An annual term has one period per monthly allowance.
	BillingPeriod *BillingPeriod `json:"billing_period" xml:"billing_period" required:"true"`
	StartUnix     int            `json:"start_unix" xml:"start_unix" required:"true"`
	// When the period closed; earlier than scheduled after a tier change.
	EndUnix int `json:"end_unix" xml:"end_unix" required:"true"`
	// Why a period ended. Stripe values map from ``invoice.billing_reason``.
	ClosedBy        ReceptionGrantReason    `json:"closed_by" xml:"closed_by" required:"true"`
	Tier            *ResellerPeriodTier     `json:"tier" xml:"tier" required:"true"`
	Counters        *ResellerPeriodCounters `json:"counters" xml:"counters" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionResellerBillingPeriod) GetBillingCycleId() (value string) {
	if r == nil {
		return
	}
	return r.BillingCycleId
}

func (r *ReceptionResellerBillingPeriod) GetBillingPeriod() (value *BillingPeriod) {
	if r == nil {
		return
	}
	return r.BillingPeriod
}

func (r *ReceptionResellerBillingPeriod) GetStartUnix() (value int) {
	if r == nil {
		return
	}
	return r.StartUnix
}

func (r *ReceptionResellerBillingPeriod) GetEndUnix() (value int) {
	if r == nil {
		return
	}
	return r.EndUnix
}

func (r *ReceptionResellerBillingPeriod) GetClosedBy() (value ReceptionGrantReason) {
	if r == nil {
		return
	}
	return r.ClosedBy
}

func (r *ReceptionResellerBillingPeriod) GetTier() (value *ResellerPeriodTier) {
	if r == nil {
		return
	}
	return r.Tier
}

func (r *ReceptionResellerBillingPeriod) GetCounters() (value *ResellerPeriodCounters) {
	if r == nil {
		return
	}
	return r.Counters
}

func (r *ReceptionResellerBillingPeriod) SetBillingCycleId(billingCycleId string) {
	r.BillingCycleId = billingCycleId
}

func (r *ReceptionResellerBillingPeriod) SetBillingPeriod(billingPeriod *BillingPeriod) {
	r.BillingPeriod = billingPeriod
}

func (r *ReceptionResellerBillingPeriod) SetStartUnix(startUnix int) {
	r.StartUnix = startUnix
}

func (r *ReceptionResellerBillingPeriod) SetEndUnix(endUnix int) {
	r.EndUnix = endUnix
}

func (r *ReceptionResellerBillingPeriod) SetClosedBy(closedBy ReceptionGrantReason) {
	r.ClosedBy = closedBy
}

func (r *ReceptionResellerBillingPeriod) SetTier(tier *ResellerPeriodTier) {
	r.Tier = tier
}

func (r *ReceptionResellerBillingPeriod) SetCounters(counters *ResellerPeriodCounters) {
	r.Counters = counters
}

func (r *ReceptionResellerBillingPeriod) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionResellerBillingPeriod) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionResellerBillingPeriod to string"
	}
	return string(jsonData)
}

func (r *ReceptionResellerBillingPeriod) UnmarshalJSON(data []byte) error {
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

func (r *ReceptionResellerBillingPeriod) MarshalJSON() ([]byte, error) {
	type embed ReceptionResellerBillingPeriod
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
