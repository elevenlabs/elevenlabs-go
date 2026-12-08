package types

import (
	"fmt"
)

type AgentIssueSource string

const (
	AgentIssueSourceQa     AgentIssueSource = "qa"
	AgentIssueSourceAgent  AgentIssueSource = "agent"
	AgentIssueSourceManual AgentIssueSource = "manual"
)

func NewAgentIssueSourceFromString(s string) (AgentIssueSource, error) {
	switch s {
	case "qa":
		return AgentIssueSourceQa, nil
	case "agent":
		return AgentIssueSourceAgent, nil
	case "manual":
		return AgentIssueSourceManual, nil
	}
	var t AgentIssueSource
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e AgentIssueSource) Ptr() *AgentIssueSource {
	return &e
}
