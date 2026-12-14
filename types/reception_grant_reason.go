package types

import (
	"fmt"
)

// Why a period ended. Stripe values map from “invoice.billing_reason“.
type ReceptionGrantReason string

const (
	ReceptionGrantReasonNewSubscription   ReceptionGrantReason = "new_subscription"
	ReceptionGrantReasonRenewal           ReceptionGrantReason = "renewal"
	ReceptionGrantReasonTierChange        ReceptionGrantReason = "tier_change"
	ReceptionGrantReasonAnnualRefresh     ReceptionGrantReason = "annual_refresh"
	ReceptionGrantReasonTrial             ReceptionGrantReason = "trial"
	ReceptionGrantReasonAdmin             ReceptionGrantReason = "admin"
	ReceptionGrantReasonSubscriptionEnded ReceptionGrantReason = "subscription_ended"
)

func NewReceptionGrantReasonFromString(s string) (ReceptionGrantReason, error) {
	switch s {
	case "new_subscription":
		return ReceptionGrantReasonNewSubscription, nil
	case "renewal":
		return ReceptionGrantReasonRenewal, nil
	case "tier_change":
		return ReceptionGrantReasonTierChange, nil
	case "annual_refresh":
		return ReceptionGrantReasonAnnualRefresh, nil
	case "trial":
		return ReceptionGrantReasonTrial, nil
	case "admin":
		return ReceptionGrantReasonAdmin, nil
	case "subscription_ended":
		return ReceptionGrantReasonSubscriptionEnded, nil
	}
	var t ReceptionGrantReason
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ReceptionGrantReason) Ptr() *ReceptionGrantReason {
	return &e
}
