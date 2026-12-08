package types

import (
	"fmt"
)

type KeytermsUpdateRejectedReason string

const (
	KeytermsUpdateRejectedReasonTooManyTerms      KeytermsUpdateRejectedReason = "too_many_terms"
	KeytermsUpdateRejectedReasonTooManyCharacters KeytermsUpdateRejectedReason = "too_many_characters"
	KeytermsUpdateRejectedReasonInvalidKeyterm    KeytermsUpdateRejectedReason = "invalid_keyterm"
)

func NewKeytermsUpdateRejectedReasonFromString(s string) (KeytermsUpdateRejectedReason, error) {
	switch s {
	case "too_many_terms":
		return KeytermsUpdateRejectedReasonTooManyTerms, nil
	case "too_many_characters":
		return KeytermsUpdateRejectedReasonTooManyCharacters, nil
	case "invalid_keyterm":
		return KeytermsUpdateRejectedReasonInvalidKeyterm, nil
	}
	var t KeytermsUpdateRejectedReason
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e KeytermsUpdateRejectedReason) Ptr() *KeytermsUpdateRejectedReason {
	return &e
}
