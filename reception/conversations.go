package reception

import (
	big "math/big"
)

var (
	listConversationsRequestFieldAgentId             = big.NewInt(1 << 0)
	listConversationsRequestFieldCursor              = big.NewInt(1 << 1)
	listConversationsRequestFieldPageSize            = big.NewInt(1 << 2)
	listConversationsRequestFieldCallStartAfterUnix  = big.NewInt(1 << 3)
	listConversationsRequestFieldCallStartBeforeUnix = big.NewInt(1 << 4)
	listConversationsRequestFieldXiWorkspaceId       = big.NewInt(1 << 5)
)

type ListConversationsRequest struct {
	AgentId             *string `json:"-" url:"agent_id,omitempty"`
	Cursor              *string `json:"-" url:"cursor,omitempty"`
	PageSize            *int    `json:"-" url:"page_size,omitempty"`
	CallStartAfterUnix  *int    `json:"-" url:"call_start_after_unix,omitempty"`
	CallStartBeforeUnix *int    `json:"-" url:"call_start_before_unix,omitempty"`
	XiWorkspaceId       string  `json:"-" url:"xi-workspace-id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListConversationsRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetAgentId sets the AgentId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetAgentId(agentId *string) {
	l.AgentId = agentId
	l.require(listConversationsRequestFieldAgentId)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listConversationsRequestFieldCursor)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listConversationsRequestFieldPageSize)
}

// SetCallStartAfterUnix sets the CallStartAfterUnix field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetCallStartAfterUnix(callStartAfterUnix *int) {
	l.CallStartAfterUnix = callStartAfterUnix
	l.require(listConversationsRequestFieldCallStartAfterUnix)
}

// SetCallStartBeforeUnix sets the CallStartBeforeUnix field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetCallStartBeforeUnix(callStartBeforeUnix *int) {
	l.CallStartBeforeUnix = callStartBeforeUnix
	l.require(listConversationsRequestFieldCallStartBeforeUnix)
}

// SetXiWorkspaceId sets the XiWorkspaceId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetXiWorkspaceId(xiWorkspaceId string) {
	l.XiWorkspaceId = xiWorkspaceId
	l.require(listConversationsRequestFieldXiWorkspaceId)
}

var (
	getConversationsRequestFieldXiWorkspaceId = big.NewInt(1 << 0)
)

type GetConversationsRequest struct {
	XiWorkspaceId string `json:"-" url:"xi-workspace-id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetConversationsRequest) require(field *big.Int) {
	if g.explicitFields == nil {
		g.explicitFields = big.NewInt(0)
	}
	g.explicitFields.Or(g.explicitFields, field)
}

// SetXiWorkspaceId sets the XiWorkspaceId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetConversationsRequest) SetXiWorkspaceId(xiWorkspaceId string) {
	g.XiWorkspaceId = xiWorkspaceId
	g.require(getConversationsRequestFieldXiWorkspaceId)
}

var (
	getRecordingConversationsRequestFieldXiWorkspaceId = big.NewInt(1 << 0)
)

type GetRecordingConversationsRequest struct {
	XiWorkspaceId string `json:"-" url:"xi-workspace-id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetRecordingConversationsRequest) require(field *big.Int) {
	if g.explicitFields == nil {
		g.explicitFields = big.NewInt(0)
	}
	g.explicitFields.Or(g.explicitFields, field)
}

// SetXiWorkspaceId sets the XiWorkspaceId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetRecordingConversationsRequest) SetXiWorkspaceId(xiWorkspaceId string) {
	g.XiWorkspaceId = xiWorkspaceId
	g.require(getRecordingConversationsRequestFieldXiWorkspaceId)
}
