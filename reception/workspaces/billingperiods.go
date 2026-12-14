package workspaces

import (
	big "math/big"
)

var (
	listBillingPeriodsRequestFieldPeriods        = big.NewInt(1 << 0)
	listBillingPeriodsRequestFieldEndedAfterUnix = big.NewInt(1 << 1)
	listBillingPeriodsRequestFieldCursor         = big.NewInt(1 << 2)
	listBillingPeriodsRequestFieldPageSize       = big.NewInt(1 << 3)
)

type ListBillingPeriodsRequest struct {
	Periods        *int    `json:"-" url:"periods,omitempty"`
	EndedAfterUnix *int    `json:"-" url:"ended_after_unix,omitempty"`
	Cursor         *string `json:"-" url:"cursor,omitempty"`
	PageSize       *int    `json:"-" url:"page_size,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListBillingPeriodsRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetPeriods sets the Periods field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBillingPeriodsRequest) SetPeriods(periods *int) {
	l.Periods = periods
	l.require(listBillingPeriodsRequestFieldPeriods)
}

// SetEndedAfterUnix sets the EndedAfterUnix field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBillingPeriodsRequest) SetEndedAfterUnix(endedAfterUnix *int) {
	l.EndedAfterUnix = endedAfterUnix
	l.require(listBillingPeriodsRequestFieldEndedAfterUnix)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBillingPeriodsRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listBillingPeriodsRequestFieldCursor)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBillingPeriodsRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listBillingPeriodsRequestFieldPageSize)
}

var (
	getBillingPeriodsRequestFieldPeriods        = big.NewInt(1 << 0)
	getBillingPeriodsRequestFieldEndedAfterUnix = big.NewInt(1 << 1)
)

type GetBillingPeriodsRequest struct {
	Periods        *int `json:"-" url:"periods,omitempty"`
	EndedAfterUnix *int `json:"-" url:"ended_after_unix,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetBillingPeriodsRequest) require(field *big.Int) {
	if g.explicitFields == nil {
		g.explicitFields = big.NewInt(0)
	}
	g.explicitFields.Or(g.explicitFields, field)
}

// SetPeriods sets the Periods field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetBillingPeriodsRequest) SetPeriods(periods *int) {
	g.Periods = periods
	g.require(getBillingPeriodsRequestFieldPeriods)
}

// SetEndedAfterUnix sets the EndedAfterUnix field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetBillingPeriodsRequest) SetEndedAfterUnix(endedAfterUnix *int) {
	g.EndedAfterUnix = endedAfterUnix
	g.require(getBillingPeriodsRequestFieldEndedAfterUnix)
}
