package types

import (
	"fmt"
)

type ReceptionConversationDetailStatus string

const (
	ReceptionConversationDetailStatusInitiated  ReceptionConversationDetailStatus = "initiated"
	ReceptionConversationDetailStatusInProgress ReceptionConversationDetailStatus = "in-progress"
	ReceptionConversationDetailStatusProcessing ReceptionConversationDetailStatus = "processing"
	ReceptionConversationDetailStatusDone       ReceptionConversationDetailStatus = "done"
	ReceptionConversationDetailStatusFailed     ReceptionConversationDetailStatus = "failed"
)

func NewReceptionConversationDetailStatusFromString(s string) (ReceptionConversationDetailStatus, error) {
	switch s {
	case "initiated":
		return ReceptionConversationDetailStatusInitiated, nil
	case "in-progress":
		return ReceptionConversationDetailStatusInProgress, nil
	case "processing":
		return ReceptionConversationDetailStatusProcessing, nil
	case "done":
		return ReceptionConversationDetailStatusDone, nil
	case "failed":
		return ReceptionConversationDetailStatusFailed, nil
	}
	var t ReceptionConversationDetailStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ReceptionConversationDetailStatus) Ptr() *ReceptionConversationDetailStatus {
	return &e
}
