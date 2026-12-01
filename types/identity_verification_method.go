package types

import (
	"fmt"
)

type IdentityVerificationMethod string

const (
	IdentityVerificationMethodUnverified        IdentityVerificationMethod = "unverified"
	IdentityVerificationMethodWorkspaceAsserted IdentityVerificationMethod = "workspace_asserted"
	IdentityVerificationMethodProviderAsserted  IdentityVerificationMethod = "provider_asserted"
	IdentityVerificationMethodChallengeVerified IdentityVerificationMethod = "challenge_verified"
)

func NewIdentityVerificationMethodFromString(s string) (IdentityVerificationMethod, error) {
	switch s {
	case "unverified":
		return IdentityVerificationMethodUnverified, nil
	case "workspace_asserted":
		return IdentityVerificationMethodWorkspaceAsserted, nil
	case "provider_asserted":
		return IdentityVerificationMethodProviderAsserted, nil
	case "challenge_verified":
		return IdentityVerificationMethodChallengeVerified, nil
	}
	var t IdentityVerificationMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e IdentityVerificationMethod) Ptr() *IdentityVerificationMethod {
	return &e
}
