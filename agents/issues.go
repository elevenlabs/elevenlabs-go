package agents

import (
	types "github.com/elevenlabs/elevenlabs-go/types"
	big "math/big"
)

var (
	listIssuesRequestFieldPageSize           = big.NewInt(1 << 0)
	listIssuesRequestFieldConversationId     = big.NewInt(1 << 1)
	listIssuesRequestFieldStatus             = big.NewInt(1 << 2)
	listIssuesRequestFieldSources            = big.NewInt(1 << 3)
	listIssuesRequestFieldPriorities         = big.NewInt(1 << 4)
	listIssuesRequestFieldSortBy             = big.NewInt(1 << 5)
	listIssuesRequestFieldOwnerUserId        = big.NewInt(1 << 6)
	listIssuesRequestFieldAssigneeUserId     = big.NewInt(1 << 7)
	listIssuesRequestFieldLabel              = big.NewInt(1 << 8)
	listIssuesRequestFieldMergedIntoIssueId  = big.NewInt(1 << 9)
	listIssuesRequestFieldMergedIntoTicketId = big.NewInt(1 << 10)
	listIssuesRequestFieldSearch             = big.NewInt(1 << 11)
	listIssuesRequestFieldCursor             = big.NewInt(1 << 12)
)

type ListIssuesRequest struct {
	PageSize           *int                        `json:"-" url:"page_size,omitempty"`
	ConversationId     *string                     `json:"-" url:"conversation_id,omitempty"`
	Status             *types.AgentIssueStatus     `json:"-" url:"status,omitempty"`
	Sources            []*types.AgentIssueSource   `json:"-" url:"sources,omitempty"`
	Priorities         []*types.AgentIssuePriority `json:"-" url:"priorities,omitempty"`
	SortBy             *types.AgentIssueSortBy     `json:"-" url:"sort_by,omitempty"`
	OwnerUserId        *string                     `json:"-" url:"owner_user_id,omitempty"`
	AssigneeUserId     *string                     `json:"-" url:"assignee_user_id,omitempty"`
	Label              *string                     `json:"-" url:"label,omitempty"`
	MergedIntoIssueId  *string                     `json:"-" url:"merged_into_issue_id,omitempty"`
	MergedIntoTicketId *string                     `json:"-" url:"merged_into_ticket_id,omitempty"`
	Search             *string                     `json:"-" url:"search,omitempty"`
	Cursor             *string                     `json:"-" url:"cursor,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListIssuesRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listIssuesRequestFieldPageSize)
}

// SetConversationId sets the ConversationId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetConversationId(conversationId *string) {
	l.ConversationId = conversationId
	l.require(listIssuesRequestFieldConversationId)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetStatus(status *types.AgentIssueStatus) {
	l.Status = status
	l.require(listIssuesRequestFieldStatus)
}

// SetSources sets the Sources field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetSources(sources []*types.AgentIssueSource) {
	l.Sources = sources
	l.require(listIssuesRequestFieldSources)
}

// SetPriorities sets the Priorities field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetPriorities(priorities []*types.AgentIssuePriority) {
	l.Priorities = priorities
	l.require(listIssuesRequestFieldPriorities)
}

// SetSortBy sets the SortBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetSortBy(sortBy *types.AgentIssueSortBy) {
	l.SortBy = sortBy
	l.require(listIssuesRequestFieldSortBy)
}

// SetOwnerUserId sets the OwnerUserId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetOwnerUserId(ownerUserId *string) {
	l.OwnerUserId = ownerUserId
	l.require(listIssuesRequestFieldOwnerUserId)
}

// SetAssigneeUserId sets the AssigneeUserId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetAssigneeUserId(assigneeUserId *string) {
	l.AssigneeUserId = assigneeUserId
	l.require(listIssuesRequestFieldAssigneeUserId)
}

// SetLabel sets the Label field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetLabel(label *string) {
	l.Label = label
	l.require(listIssuesRequestFieldLabel)
}

// SetMergedIntoIssueId sets the MergedIntoIssueId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetMergedIntoIssueId(mergedIntoIssueId *string) {
	l.MergedIntoIssueId = mergedIntoIssueId
	l.require(listIssuesRequestFieldMergedIntoIssueId)
}

// SetMergedIntoTicketId sets the MergedIntoTicketId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetMergedIntoTicketId(mergedIntoTicketId *string) {
	l.MergedIntoTicketId = mergedIntoTicketId
	l.require(listIssuesRequestFieldMergedIntoTicketId)
}

// SetSearch sets the Search field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetSearch(search *string) {
	l.Search = search
	l.require(listIssuesRequestFieldSearch)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListIssuesRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listIssuesRequestFieldCursor)
}

var (
	listForWorkspaceIssuesRequestFieldPageSize           = big.NewInt(1 << 0)
	listForWorkspaceIssuesRequestFieldAgentId            = big.NewInt(1 << 1)
	listForWorkspaceIssuesRequestFieldConversationId     = big.NewInt(1 << 2)
	listForWorkspaceIssuesRequestFieldStatus             = big.NewInt(1 << 3)
	listForWorkspaceIssuesRequestFieldSources            = big.NewInt(1 << 4)
	listForWorkspaceIssuesRequestFieldPriorities         = big.NewInt(1 << 5)
	listForWorkspaceIssuesRequestFieldSortBy             = big.NewInt(1 << 6)
	listForWorkspaceIssuesRequestFieldOwnerUserId        = big.NewInt(1 << 7)
	listForWorkspaceIssuesRequestFieldAssigneeUserId     = big.NewInt(1 << 8)
	listForWorkspaceIssuesRequestFieldLabel              = big.NewInt(1 << 9)
	listForWorkspaceIssuesRequestFieldMergedIntoIssueId  = big.NewInt(1 << 10)
	listForWorkspaceIssuesRequestFieldMergedIntoTicketId = big.NewInt(1 << 11)
	listForWorkspaceIssuesRequestFieldSearch             = big.NewInt(1 << 12)
	listForWorkspaceIssuesRequestFieldCursor             = big.NewInt(1 << 13)
)

type ListForWorkspaceIssuesRequest struct {
	PageSize           *int                        `json:"-" url:"page_size,omitempty"`
	AgentId            *string                     `json:"-" url:"agent_id,omitempty"`
	ConversationId     *string                     `json:"-" url:"conversation_id,omitempty"`
	Status             *types.AgentIssueStatus     `json:"-" url:"status,omitempty"`
	Sources            []*types.AgentIssueSource   `json:"-" url:"sources,omitempty"`
	Priorities         []*types.AgentIssuePriority `json:"-" url:"priorities,omitempty"`
	SortBy             *types.AgentIssueSortBy     `json:"-" url:"sort_by,omitempty"`
	OwnerUserId        *string                     `json:"-" url:"owner_user_id,omitempty"`
	AssigneeUserId     *string                     `json:"-" url:"assignee_user_id,omitempty"`
	Label              *string                     `json:"-" url:"label,omitempty"`
	MergedIntoIssueId  *string                     `json:"-" url:"merged_into_issue_id,omitempty"`
	MergedIntoTicketId *string                     `json:"-" url:"merged_into_ticket_id,omitempty"`
	Search             *string                     `json:"-" url:"search,omitempty"`
	Cursor             *string                     `json:"-" url:"cursor,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListForWorkspaceIssuesRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listForWorkspaceIssuesRequestFieldPageSize)
}

// SetAgentId sets the AgentId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetAgentId(agentId *string) {
	l.AgentId = agentId
	l.require(listForWorkspaceIssuesRequestFieldAgentId)
}

// SetConversationId sets the ConversationId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetConversationId(conversationId *string) {
	l.ConversationId = conversationId
	l.require(listForWorkspaceIssuesRequestFieldConversationId)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetStatus(status *types.AgentIssueStatus) {
	l.Status = status
	l.require(listForWorkspaceIssuesRequestFieldStatus)
}

// SetSources sets the Sources field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetSources(sources []*types.AgentIssueSource) {
	l.Sources = sources
	l.require(listForWorkspaceIssuesRequestFieldSources)
}

// SetPriorities sets the Priorities field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetPriorities(priorities []*types.AgentIssuePriority) {
	l.Priorities = priorities
	l.require(listForWorkspaceIssuesRequestFieldPriorities)
}

// SetSortBy sets the SortBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetSortBy(sortBy *types.AgentIssueSortBy) {
	l.SortBy = sortBy
	l.require(listForWorkspaceIssuesRequestFieldSortBy)
}

// SetOwnerUserId sets the OwnerUserId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetOwnerUserId(ownerUserId *string) {
	l.OwnerUserId = ownerUserId
	l.require(listForWorkspaceIssuesRequestFieldOwnerUserId)
}

// SetAssigneeUserId sets the AssigneeUserId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetAssigneeUserId(assigneeUserId *string) {
	l.AssigneeUserId = assigneeUserId
	l.require(listForWorkspaceIssuesRequestFieldAssigneeUserId)
}

// SetLabel sets the Label field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetLabel(label *string) {
	l.Label = label
	l.require(listForWorkspaceIssuesRequestFieldLabel)
}

// SetMergedIntoIssueId sets the MergedIntoIssueId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetMergedIntoIssueId(mergedIntoIssueId *string) {
	l.MergedIntoIssueId = mergedIntoIssueId
	l.require(listForWorkspaceIssuesRequestFieldMergedIntoIssueId)
}

// SetMergedIntoTicketId sets the MergedIntoTicketId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetMergedIntoTicketId(mergedIntoTicketId *string) {
	l.MergedIntoTicketId = mergedIntoTicketId
	l.require(listForWorkspaceIssuesRequestFieldMergedIntoTicketId)
}

// SetSearch sets the Search field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetSearch(search *string) {
	l.Search = search
	l.require(listForWorkspaceIssuesRequestFieldSearch)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceIssuesRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listForWorkspaceIssuesRequestFieldCursor)
}
