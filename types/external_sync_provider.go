package types

import (
	"fmt"
)

type ExternalSyncProvider string

const (
	ExternalSyncProviderGoogleDrive ExternalSyncProvider = "google_drive"
	ExternalSyncProviderSharepoint  ExternalSyncProvider = "sharepoint"
)

func NewExternalSyncProviderFromString(s string) (ExternalSyncProvider, error) {
	switch s {
	case "google_drive":
		return ExternalSyncProviderGoogleDrive, nil
	case "sharepoint":
		return ExternalSyncProviderSharepoint, nil
	}
	var t ExternalSyncProvider
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ExternalSyncProvider) Ptr() *ExternalSyncProvider {
	return &e
}
