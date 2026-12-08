package types

import (
	"fmt"
)

type AgentIssuePriority string

const (
	AgentIssuePriorityLow    AgentIssuePriority = "low"
	AgentIssuePriorityMedium AgentIssuePriority = "medium"
	AgentIssuePriorityHigh   AgentIssuePriority = "high"
	AgentIssuePriorityUrgent AgentIssuePriority = "urgent"
)

func NewAgentIssuePriorityFromString(s string) (AgentIssuePriority, error) {
	switch s {
	case "low":
		return AgentIssuePriorityLow, nil
	case "medium":
		return AgentIssuePriorityMedium, nil
	case "high":
		return AgentIssuePriorityHigh, nil
	case "urgent":
		return AgentIssuePriorityUrgent, nil
	}
	var t AgentIssuePriority
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e AgentIssuePriority) Ptr() *AgentIssuePriority {
	return &e
}
