package types

import (
	"fmt"
)

type ReceptionConversationDirection string

const (
	ReceptionConversationDirectionInbound  ReceptionConversationDirection = "inbound"
	ReceptionConversationDirectionOutbound ReceptionConversationDirection = "outbound"
)

func NewReceptionConversationDirectionFromString(s string) (ReceptionConversationDirection, error) {
	switch s {
	case "inbound":
		return ReceptionConversationDirectionInbound, nil
	case "outbound":
		return ReceptionConversationDirectionOutbound, nil
	}
	var t ReceptionConversationDirection
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ReceptionConversationDirection) Ptr() *ReceptionConversationDirection {
	return &e
}
