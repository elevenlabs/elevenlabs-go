package agents

import (
	types "github.com/elevenlabs/elevenlabs-go/types"
	big "math/big"
)

var (
	listTriageTicketsRequestFieldPageSize           = big.NewInt(1 << 0)
	listTriageTicketsRequestFieldConversationId     = big.NewInt(1 << 1)
	listTriageTicketsRequestFieldStatus             = big.NewInt(1 << 2)
	listTriageTicketsRequestFieldSources            = big.NewInt(1 << 3)
	listTriageTicketsRequestFieldPriorities         = big.NewInt(1 << 4)
	listTriageTicketsRequestFieldSortBy             = big.NewInt(1 << 5)
	listTriageTicketsRequestFieldOwnerUserId        = big.NewInt(1 << 6)
	listTriageTicketsRequestFieldAssigneeUserId     = big.NewInt(1 << 7)
	listTriageTicketsRequestFieldLabel              = big.NewInt(1 << 8)
	listTriageTicketsRequestFieldMergedIntoIssueId  = big.NewInt(1 << 9)
	listTriageTicketsRequestFieldMergedIntoTicketId = big.NewInt(1 << 10)
	listTriageTicketsRequestFieldSearch             = big.NewInt(1 << 11)
	listTriageTicketsRequestFieldCursor             = big.NewInt(1 << 12)
)

type ListTriageTicketsRequest struct {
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

func (l *ListTriageTicketsRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listTriageTicketsRequestFieldPageSize)
}

// SetConversationId sets the ConversationId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetConversationId(conversationId *string) {
	l.ConversationId = conversationId
	l.require(listTriageTicketsRequestFieldConversationId)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetStatus(status *types.AgentIssueStatus) {
	l.Status = status
	l.require(listTriageTicketsRequestFieldStatus)
}

// SetSources sets the Sources field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetSources(sources []*types.AgentIssueSource) {
	l.Sources = sources
	l.require(listTriageTicketsRequestFieldSources)
}

// SetPriorities sets the Priorities field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetPriorities(priorities []*types.AgentIssuePriority) {
	l.Priorities = priorities
	l.require(listTriageTicketsRequestFieldPriorities)
}

// SetSortBy sets the SortBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetSortBy(sortBy *types.AgentIssueSortBy) {
	l.SortBy = sortBy
	l.require(listTriageTicketsRequestFieldSortBy)
}

// SetOwnerUserId sets the OwnerUserId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetOwnerUserId(ownerUserId *string) {
	l.OwnerUserId = ownerUserId
	l.require(listTriageTicketsRequestFieldOwnerUserId)
}

// SetAssigneeUserId sets the AssigneeUserId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetAssigneeUserId(assigneeUserId *string) {
	l.AssigneeUserId = assigneeUserId
	l.require(listTriageTicketsRequestFieldAssigneeUserId)
}

// SetLabel sets the Label field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetLabel(label *string) {
	l.Label = label
	l.require(listTriageTicketsRequestFieldLabel)
}

// SetMergedIntoIssueId sets the MergedIntoIssueId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetMergedIntoIssueId(mergedIntoIssueId *string) {
	l.MergedIntoIssueId = mergedIntoIssueId
	l.require(listTriageTicketsRequestFieldMergedIntoIssueId)
}

// SetMergedIntoTicketId sets the MergedIntoTicketId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetMergedIntoTicketId(mergedIntoTicketId *string) {
	l.MergedIntoTicketId = mergedIntoTicketId
	l.require(listTriageTicketsRequestFieldMergedIntoTicketId)
}

// SetSearch sets the Search field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetSearch(search *string) {
	l.Search = search
	l.require(listTriageTicketsRequestFieldSearch)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTriageTicketsRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listTriageTicketsRequestFieldCursor)
}

var (
	listForWorkspaceTriageTicketsRequestFieldPageSize           = big.NewInt(1 << 0)
	listForWorkspaceTriageTicketsRequestFieldAgentId            = big.NewInt(1 << 1)
	listForWorkspaceTriageTicketsRequestFieldConversationId     = big.NewInt(1 << 2)
	listForWorkspaceTriageTicketsRequestFieldStatus             = big.NewInt(1 << 3)
	listForWorkspaceTriageTicketsRequestFieldSources            = big.NewInt(1 << 4)
	listForWorkspaceTriageTicketsRequestFieldPriorities         = big.NewInt(1 << 5)
	listForWorkspaceTriageTicketsRequestFieldSortBy             = big.NewInt(1 << 6)
	listForWorkspaceTriageTicketsRequestFieldOwnerUserId        = big.NewInt(1 << 7)
	listForWorkspaceTriageTicketsRequestFieldAssigneeUserId     = big.NewInt(1 << 8)
	listForWorkspaceTriageTicketsRequestFieldLabel              = big.NewInt(1 << 9)
	listForWorkspaceTriageTicketsRequestFieldMergedIntoIssueId  = big.NewInt(1 << 10)
	listForWorkspaceTriageTicketsRequestFieldMergedIntoTicketId = big.NewInt(1 << 11)
	listForWorkspaceTriageTicketsRequestFieldSearch             = big.NewInt(1 << 12)
	listForWorkspaceTriageTicketsRequestFieldCursor             = big.NewInt(1 << 13)
)

type ListForWorkspaceTriageTicketsRequest struct {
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

func (l *ListForWorkspaceTriageTicketsRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listForWorkspaceTriageTicketsRequestFieldPageSize)
}

// SetAgentId sets the AgentId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetAgentId(agentId *string) {
	l.AgentId = agentId
	l.require(listForWorkspaceTriageTicketsRequestFieldAgentId)
}

// SetConversationId sets the ConversationId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetConversationId(conversationId *string) {
	l.ConversationId = conversationId
	l.require(listForWorkspaceTriageTicketsRequestFieldConversationId)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetStatus(status *types.AgentIssueStatus) {
	l.Status = status
	l.require(listForWorkspaceTriageTicketsRequestFieldStatus)
}

// SetSources sets the Sources field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetSources(sources []*types.AgentIssueSource) {
	l.Sources = sources
	l.require(listForWorkspaceTriageTicketsRequestFieldSources)
}

// SetPriorities sets the Priorities field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetPriorities(priorities []*types.AgentIssuePriority) {
	l.Priorities = priorities
	l.require(listForWorkspaceTriageTicketsRequestFieldPriorities)
}

// SetSortBy sets the SortBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetSortBy(sortBy *types.AgentIssueSortBy) {
	l.SortBy = sortBy
	l.require(listForWorkspaceTriageTicketsRequestFieldSortBy)
}

// SetOwnerUserId sets the OwnerUserId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetOwnerUserId(ownerUserId *string) {
	l.OwnerUserId = ownerUserId
	l.require(listForWorkspaceTriageTicketsRequestFieldOwnerUserId)
}

// SetAssigneeUserId sets the AssigneeUserId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetAssigneeUserId(assigneeUserId *string) {
	l.AssigneeUserId = assigneeUserId
	l.require(listForWorkspaceTriageTicketsRequestFieldAssigneeUserId)
}

// SetLabel sets the Label field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetLabel(label *string) {
	l.Label = label
	l.require(listForWorkspaceTriageTicketsRequestFieldLabel)
}

// SetMergedIntoIssueId sets the MergedIntoIssueId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetMergedIntoIssueId(mergedIntoIssueId *string) {
	l.MergedIntoIssueId = mergedIntoIssueId
	l.require(listForWorkspaceTriageTicketsRequestFieldMergedIntoIssueId)
}

// SetMergedIntoTicketId sets the MergedIntoTicketId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetMergedIntoTicketId(mergedIntoTicketId *string) {
	l.MergedIntoTicketId = mergedIntoTicketId
	l.require(listForWorkspaceTriageTicketsRequestFieldMergedIntoTicketId)
}

// SetSearch sets the Search field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetSearch(search *string) {
	l.Search = search
	l.require(listForWorkspaceTriageTicketsRequestFieldSearch)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListForWorkspaceTriageTicketsRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listForWorkspaceTriageTicketsRequestFieldCursor)
}
