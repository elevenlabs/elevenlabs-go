package types

import (
	"fmt"
)

type ConversationGroupSharingSummaryEveryoneRole string

const (
	ConversationGroupSharingSummaryEveryoneRoleAdmin     ConversationGroupSharingSummaryEveryoneRole = "admin"
	ConversationGroupSharingSummaryEveryoneRoleEditor    ConversationGroupSharingSummaryEveryoneRole = "editor"
	ConversationGroupSharingSummaryEveryoneRoleCommenter ConversationGroupSharingSummaryEveryoneRole = "commenter"
	ConversationGroupSharingSummaryEveryoneRoleViewer    ConversationGroupSharingSummaryEveryoneRole = "viewer"
)

func NewConversationGroupSharingSummaryEveryoneRoleFromString(s string) (ConversationGroupSharingSummaryEveryoneRole, error) {
	switch s {
	case "admin":
		return ConversationGroupSharingSummaryEveryoneRoleAdmin, nil
	case "editor":
		return ConversationGroupSharingSummaryEveryoneRoleEditor, nil
	case "commenter":
		return ConversationGroupSharingSummaryEveryoneRoleCommenter, nil
	case "viewer":
		return ConversationGroupSharingSummaryEveryoneRoleViewer, nil
	}
	var t ConversationGroupSharingSummaryEveryoneRole
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ConversationGroupSharingSummaryEveryoneRole) Ptr() *ConversationGroupSharingSummaryEveryoneRole {
	return &e
}
