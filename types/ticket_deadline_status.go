package types

import (
	"fmt"
)

type TicketDeadlineStatus string

const (
	TicketDeadlineStatusOverdue TicketDeadlineStatus = "overdue"
	TicketDeadlineStatusOnTrack TicketDeadlineStatus = "on_track"
)

func NewTicketDeadlineStatusFromString(s string) (TicketDeadlineStatus, error) {
	switch s {
	case "overdue":
		return TicketDeadlineStatusOverdue, nil
	case "on_track":
		return TicketDeadlineStatusOnTrack, nil
	}
	var t TicketDeadlineStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e TicketDeadlineStatus) Ptr() *TicketDeadlineStatus {
	return &e
}
