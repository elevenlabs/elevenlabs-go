package types

import (
	"fmt"
)

type ReceptionKnowledgeGapStatus string

const (
	ReceptionKnowledgeGapStatusOpen      ReceptionKnowledgeGapStatus = "open"
	ReceptionKnowledgeGapStatusAnswered  ReceptionKnowledgeGapStatus = "answered"
	ReceptionKnowledgeGapStatusDismissed ReceptionKnowledgeGapStatus = "dismissed"
)

func NewReceptionKnowledgeGapStatusFromString(s string) (ReceptionKnowledgeGapStatus, error) {
	switch s {
	case "open":
		return ReceptionKnowledgeGapStatusOpen, nil
	case "answered":
		return ReceptionKnowledgeGapStatusAnswered, nil
	case "dismissed":
		return ReceptionKnowledgeGapStatusDismissed, nil
	}
	var t ReceptionKnowledgeGapStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ReceptionKnowledgeGapStatus) Ptr() *ReceptionKnowledgeGapStatus {
	return &e
}
