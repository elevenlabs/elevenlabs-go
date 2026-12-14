package types

import (
	"fmt"
)

// Authentication scheme the Speech Engine server used to verify the inbound WebSocket upgrade ('ml-dsa-44', 'hs256', or 'none').
type InitAckAuthScheme string

const (
	InitAckAuthSchemeMlDsa44 InitAckAuthScheme = "ml-dsa-44"
	InitAckAuthSchemeHs256   InitAckAuthScheme = "hs256"
	InitAckAuthSchemeNone    InitAckAuthScheme = "none"
)

func NewInitAckAuthSchemeFromString(s string) (InitAckAuthScheme, error) {
	switch s {
	case "ml-dsa-44":
		return InitAckAuthSchemeMlDsa44, nil
	case "hs256":
		return InitAckAuthSchemeHs256, nil
	case "none":
		return InitAckAuthSchemeNone, nil
	}
	var t InitAckAuthScheme
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e InitAckAuthScheme) Ptr() *InitAckAuthScheme {
	return &e
}
