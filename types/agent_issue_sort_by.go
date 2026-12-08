package types

import (
	"fmt"
)

type AgentIssueSortBy string

const (
	AgentIssueSortByCreatedAt    AgentIssueSortBy = "created_at"
	AgentIssueSortByPriority     AgentIssueSortBy = "priority"
	AgentIssueSortByLastReported AgentIssueSortBy = "last_reported"
)

func NewAgentIssueSortByFromString(s string) (AgentIssueSortBy, error) {
	switch s {
	case "created_at":
		return AgentIssueSortByCreatedAt, nil
	case "priority":
		return AgentIssueSortByPriority, nil
	case "last_reported":
		return AgentIssueSortByLastReported, nil
	}
	var t AgentIssueSortBy
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e AgentIssueSortBy) Ptr() *AgentIssueSortBy {
	return &e
}
