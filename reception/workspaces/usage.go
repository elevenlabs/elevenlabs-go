package workspaces

import (
	big "math/big"
)

var (
	listUsageRequestFieldStartUnix = big.NewInt(1 << 0)
	listUsageRequestFieldEndUnix   = big.NewInt(1 << 1)
	listUsageRequestFieldCursor    = big.NewInt(1 << 2)
	listUsageRequestFieldPageSize  = big.NewInt(1 << 3)
)

type ListUsageRequest struct {
	StartUnix int     `json:"-" url:"start_unix,omitempty"`
	EndUnix   int     `json:"-" url:"end_unix,omitempty"`
	Cursor    *string `json:"-" url:"cursor,omitempty"`
	PageSize  *int    `json:"-" url:"page_size,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListUsageRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetStartUnix sets the StartUnix field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUsageRequest) SetStartUnix(startUnix int) {
	l.StartUnix = startUnix
	l.require(listUsageRequestFieldStartUnix)
}

// SetEndUnix sets the EndUnix field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUsageRequest) SetEndUnix(endUnix int) {
	l.EndUnix = endUnix
	l.require(listUsageRequestFieldEndUnix)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUsageRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listUsageRequestFieldCursor)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUsageRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listUsageRequestFieldPageSize)
}

var (
	getUsageRequestFieldStartUnix = big.NewInt(1 << 0)
	getUsageRequestFieldEndUnix   = big.NewInt(1 << 1)
)

type GetUsageRequest struct {
	StartUnix int `json:"-" url:"start_unix,omitempty"`
	EndUnix   int `json:"-" url:"end_unix,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetUsageRequest) require(field *big.Int) {
	if g.explicitFields == nil {
		g.explicitFields = big.NewInt(0)
	}
	g.explicitFields.Or(g.explicitFields, field)
}

// SetStartUnix sets the StartUnix field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetUsageRequest) SetStartUnix(startUnix int) {
	g.StartUnix = startUnix
	g.require(getUsageRequestFieldStartUnix)
}

// SetEndUnix sets the EndUnix field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetUsageRequest) SetEndUnix(endUnix int) {
	g.EndUnix = endUnix
	g.require(getUsageRequestFieldEndUnix)
}
