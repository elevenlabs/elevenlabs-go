package types

import (
	"fmt"
)

type TicketSlaStatus string

const (
	TicketSlaStatusOverdue TicketSlaStatus = "overdue"
	TicketSlaStatusOnTrack TicketSlaStatus = "on_track"
)

func NewTicketSlaStatusFromString(s string) (TicketSlaStatus, error) {
	switch s {
	case "overdue":
		return TicketSlaStatusOverdue, nil
	case "on_track":
		return TicketSlaStatusOnTrack, nil
	}
	var t TicketSlaStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e TicketSlaStatus) Ptr() *TicketSlaStatus {
	return &e
}
