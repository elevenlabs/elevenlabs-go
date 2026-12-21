package types

import (
	"fmt"
)

// Where a conversation's usage last stood against its allowance.
type ReceptionUsageState string

const (
	ReceptionUsageStateWithinAllowance ReceptionUsageState = "within_allowance"
	ReceptionUsageStateOverage         ReceptionUsageState = "overage"
	ReceptionUsageStateStopped         ReceptionUsageState = "stopped"
)

func NewReceptionUsageStateFromString(s string) (ReceptionUsageState, error) {
	switch s {
	case "within_allowance":
		return ReceptionUsageStateWithinAllowance, nil
	case "overage":
		return ReceptionUsageStateOverage, nil
	case "stopped":
		return ReceptionUsageStateStopped, nil
	}
	var t ReceptionUsageState
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ReceptionUsageState) Ptr() *ReceptionUsageState {
	return &e
}
