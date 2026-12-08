package types

import (
	"fmt"
)

type AgentIssueStatus string

const (
	AgentIssueStatusOpen       AgentIssueStatus = "open"
	AgentIssueStatusInProgress AgentIssueStatus = "in_progress"
	AgentIssueStatusResolved   AgentIssueStatus = "resolved"
	AgentIssueStatusCancelled  AgentIssueStatus = "cancelled"
	AgentIssueStatusMerged     AgentIssueStatus = "merged"
)

func NewAgentIssueStatusFromString(s string) (AgentIssueStatus, error) {
	switch s {
	case "open":
		return AgentIssueStatusOpen, nil
	case "in_progress":
		return AgentIssueStatusInProgress, nil
	case "resolved":
		return AgentIssueStatusResolved, nil
	case "cancelled":
		return AgentIssueStatusCancelled, nil
	case "merged":
		return AgentIssueStatusMerged, nil
	}
	var t AgentIssueStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e AgentIssueStatus) Ptr() *AgentIssueStatus {
	return &e
}
