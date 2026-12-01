package types

import (
	"fmt"
)

type ResellerWorkspaceSort string

const (
	ResellerWorkspaceSortNewest ResellerWorkspaceSort = "newest"
	ResellerWorkspaceSortOldest ResellerWorkspaceSort = "oldest"
	ResellerWorkspaceSortName   ResellerWorkspaceSort = "name"
)

func NewResellerWorkspaceSortFromString(s string) (ResellerWorkspaceSort, error) {
	switch s {
	case "newest":
		return ResellerWorkspaceSortNewest, nil
	case "oldest":
		return ResellerWorkspaceSortOldest, nil
	case "name":
		return ResellerWorkspaceSortName, nil
	}
	var t ResellerWorkspaceSort
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ResellerWorkspaceSort) Ptr() *ResellerWorkspaceSort {
	return &e
}
