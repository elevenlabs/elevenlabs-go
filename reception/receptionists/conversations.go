package receptionists

import (
	big "math/big"
)

var (
	listConversationsRequestFieldCursor              = big.NewInt(1 << 0)
	listConversationsRequestFieldPageSize            = big.NewInt(1 << 1)
	listConversationsRequestFieldCallStartAfterUnix  = big.NewInt(1 << 2)
	listConversationsRequestFieldCallStartBeforeUnix = big.NewInt(1 << 3)
	listConversationsRequestFieldXiWorkspaceId       = big.NewInt(1 << 4)
)

type ListConversationsRequest struct {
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
