package types

import (
	"fmt"
)

type TicketPriority string

const (
	TicketPriorityLow    TicketPriority = "low"
	TicketPriorityMedium TicketPriority = "medium"
	TicketPriorityHigh   TicketPriority = "high"
	TicketPriorityUrgent TicketPriority = "urgent"
)

func NewTicketPriorityFromString(s string) (TicketPriority, error) {
	switch s {
	case "low":
		return TicketPriorityLow, nil
	case "medium":
		return TicketPriorityMedium, nil
	case "high":
		return TicketPriorityHigh, nil
	case "urgent":
		return TicketPriorityUrgent, nil
	}
	var t TicketPriority
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e TicketPriority) Ptr() *TicketPriority {
	return &e
}
