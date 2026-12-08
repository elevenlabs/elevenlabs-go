package types

import (
	"fmt"
)

type BulkRowStatus string

const (
	BulkRowStatusPending   BulkRowStatus = "pending"
	BulkRowStatusRunning   BulkRowStatus = "running"
	BulkRowStatusSucceeded BulkRowStatus = "succeeded"
	BulkRowStatusFailed    BulkRowStatus = "failed"
)

func NewBulkRowStatusFromString(s string) (BulkRowStatus, error) {
	switch s {
	case "pending":
		return BulkRowStatusPending, nil
	case "running":
		return BulkRowStatusRunning, nil
	case "succeeded":
		return BulkRowStatusSucceeded, nil
	case "failed":
		return BulkRowStatusFailed, nil
	}
	var t BulkRowStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e BulkRowStatus) Ptr() *BulkRowStatus {
	return &e
}
