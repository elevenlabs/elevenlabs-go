package types

import (
	"fmt"
)

type IssueSearchMatchField string

const (
	IssueSearchMatchFieldTitle       IssueSearchMatchField = "title"
	IssueSearchMatchFieldDescription IssueSearchMatchField = "description"
	IssueSearchMatchFieldComment     IssueSearchMatchField = "comment"
	IssueSearchMatchFieldTurnComment IssueSearchMatchField = "turn_comment"
)

func NewIssueSearchMatchFieldFromString(s string) (IssueSearchMatchField, error) {
	switch s {
	case "title":
		return IssueSearchMatchFieldTitle, nil
	case "description":
		return IssueSearchMatchFieldDescription, nil
	case "comment":
		return IssueSearchMatchFieldComment, nil
	case "turn_comment":
		return IssueSearchMatchFieldTurnComment, nil
	}
	var t IssueSearchMatchField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e IssueSearchMatchField) Ptr() *IssueSearchMatchField {
	return &e
}
