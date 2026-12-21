package types

import (
	"fmt"
)

type ReceptionConversationStatus string

const (
	ReceptionConversationStatusInitiated  ReceptionConversationStatus = "initiated"
	ReceptionConversationStatusInProgress ReceptionConversationStatus = "in-progress"
	ReceptionConversationStatusProcessing ReceptionConversationStatus = "processing"
	ReceptionConversationStatusDone       ReceptionConversationStatus = "done"
	ReceptionConversationStatusFailed     ReceptionConversationStatus = "failed"
)

func NewReceptionConversationStatusFromString(s string) (ReceptionConversationStatus, error) {
	switch s {
	case "initiated":
		return ReceptionConversationStatusInitiated, nil
	case "in-progress":
		return ReceptionConversationStatusInProgress, nil
	case "processing":
		return ReceptionConversationStatusProcessing, nil
	case "done":
		return ReceptionConversationStatusDone, nil
	case "failed":
		return ReceptionConversationStatusFailed, nil
	}
	var t ReceptionConversationStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ReceptionConversationStatus) Ptr() *ReceptionConversationStatus {
	return &e
}
