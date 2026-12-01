package types

import (
	"fmt"
)

type TicketStatus string

const (
	TicketStatusOpen     TicketStatus = "open"
	TicketStatusPending  TicketStatus = "pending"
	TicketStatusWaiting  TicketStatus = "waiting"
	TicketStatusResolved TicketStatus = "resolved"
)

func NewTicketStatusFromString(s string) (TicketStatus, error) {
	switch s {
	case "open":
		return TicketStatusOpen, nil
	case "pending":
		return TicketStatusPending, nil
	case "waiting":
		return TicketStatusWaiting, nil
	case "resolved":
		return TicketStatusResolved, nil
	}
	var t TicketStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e TicketStatus) Ptr() *TicketStatus {
	return &e
}
