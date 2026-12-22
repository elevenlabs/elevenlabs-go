package types

import (
	"fmt"
)

type ReceptionTranscriptRole string

const (
	ReceptionTranscriptRoleReceptionist ReceptionTranscriptRole = "receptionist"
	ReceptionTranscriptRoleCaller       ReceptionTranscriptRole = "caller"
)

func NewReceptionTranscriptRoleFromString(s string) (ReceptionTranscriptRole, error) {
	switch s {
	case "receptionist":
		return ReceptionTranscriptRoleReceptionist, nil
	case "caller":
		return ReceptionTranscriptRoleCaller, nil
	}
	var t ReceptionTranscriptRole
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ReceptionTranscriptRole) Ptr() *ReceptionTranscriptRole {
	return &e
}
