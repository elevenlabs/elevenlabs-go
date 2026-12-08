package types

import (
	"fmt"
)

type BulkOperationStatus string

const (
	BulkOperationStatusPending             BulkOperationStatus = "pending"
	BulkOperationStatusRunning             BulkOperationStatus = "running"
	BulkOperationStatusCompleted           BulkOperationStatus = "completed"
	BulkOperationStatusCompletedWithErrors BulkOperationStatus = "completed_with_errors"
	BulkOperationStatusFailed              BulkOperationStatus = "failed"
)

func NewBulkOperationStatusFromString(s string) (BulkOperationStatus, error) {
	switch s {
	case "pending":
		return BulkOperationStatusPending, nil
	case "running":
		return BulkOperationStatusRunning, nil
	case "completed":
		return BulkOperationStatusCompleted, nil
	case "completed_with_errors":
		return BulkOperationStatusCompletedWithErrors, nil
	case "failed":
		return BulkOperationStatusFailed, nil
	}
	var t BulkOperationStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e BulkOperationStatus) Ptr() *BulkOperationStatus {
	return &e
}
