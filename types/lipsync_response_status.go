package types

import (
	"fmt"
)

// `preparing` while the media is fetched and prepared, `queued` while it waits for a lipsync worker, `processing` while it is lipsynced, `completed` once the lipsynced video is ready, `rejected` when the source can't be lipsynced (too long, no audio, unreadable), or `failed`.
type LipsyncResponseStatus string

const (
	LipsyncResponseStatusPreparing  LipsyncResponseStatus = "preparing"
	LipsyncResponseStatusQueued     LipsyncResponseStatus = "queued"
	LipsyncResponseStatusProcessing LipsyncResponseStatus = "processing"
	LipsyncResponseStatusCompleted  LipsyncResponseStatus = "completed"
	LipsyncResponseStatusFailed     LipsyncResponseStatus = "failed"
	LipsyncResponseStatusRejected   LipsyncResponseStatus = "rejected"
)

func NewLipsyncResponseStatusFromString(s string) (LipsyncResponseStatus, error) {
	switch s {
	case "preparing":
		return LipsyncResponseStatusPreparing, nil
	case "queued":
		return LipsyncResponseStatusQueued, nil
	case "processing":
		return LipsyncResponseStatusProcessing, nil
	case "completed":
		return LipsyncResponseStatusCompleted, nil
	case "failed":
		return LipsyncResponseStatusFailed, nil
	case "rejected":
		return LipsyncResponseStatusRejected, nil
	}
	var t LipsyncResponseStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e LipsyncResponseStatus) Ptr() *LipsyncResponseStatus {
	return &e
}
