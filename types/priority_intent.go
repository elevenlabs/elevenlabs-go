package types

import (
	"fmt"
)

type PriorityIntent string

const (
	PriorityIntentEmergency PriorityIntent = "emergency"
	PriorityIntentUrgent    PriorityIntent = "urgent"
	PriorityIntentNormal    PriorityIntent = "normal"
)

func NewPriorityIntentFromString(s string) (PriorityIntent, error) {
	switch s {
	case "emergency":
		return PriorityIntentEmergency, nil
	case "urgent":
		return PriorityIntentUrgent, nil
	case "normal":
		return PriorityIntentNormal, nil
	}
	var t PriorityIntent
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e PriorityIntent) Ptr() *PriorityIntent {
	return &e
}
