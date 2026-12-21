package types

import (
	"fmt"
)

type ReceptionConversationDetailDirection string

const (
	ReceptionConversationDetailDirectionInbound  ReceptionConversationDetailDirection = "inbound"
	ReceptionConversationDetailDirectionOutbound ReceptionConversationDetailDirection = "outbound"
)

func NewReceptionConversationDetailDirectionFromString(s string) (ReceptionConversationDetailDirection, error) {
	switch s {
	case "inbound":
		return ReceptionConversationDetailDirectionInbound, nil
	case "outbound":
		return ReceptionConversationDetailDirectionOutbound, nil
	}
	var t ReceptionConversationDetailDirection
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ReceptionConversationDetailDirection) Ptr() *ReceptionConversationDetailDirection {
	return &e
}
