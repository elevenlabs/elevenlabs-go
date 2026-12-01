package types

import (
	"fmt"
)

type TicketEventVisibility string

const (
	TicketEventVisibilityPublic   TicketEventVisibility = "public"
	TicketEventVisibilityInternal TicketEventVisibility = "internal"
)

func NewTicketEventVisibilityFromString(s string) (TicketEventVisibility, error) {
	switch s {
	case "public":
		return TicketEventVisibilityPublic, nil
	case "internal":
		return TicketEventVisibilityInternal, nil
	}
	var t TicketEventVisibility
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e TicketEventVisibility) Ptr() *TicketEventVisibility {
	return &e
}
