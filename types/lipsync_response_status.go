package types

import (
	"fmt"
)

// `processing` while the media is being prepared and lipsynced, `completed` once the lipsynced video is ready, or `failed`.
type LipsyncResponseStatus string

const (
	LipsyncResponseStatusPreparing  LipsyncResponseStatus = "preparing"
	LipsyncResponseStatusQueued     LipsyncResponseStatus = "queued"
	LipsyncResponseStatusProcessing LipsyncResponseStatus = "processing"
	LipsyncResponseStatusCompleted  LipsyncResponseStatus = "completed"
	LipsyncResponseStatusFailed     LipsyncResponseStatus = "failed"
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
	}
	var t LipsyncResponseStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e LipsyncResponseStatus) Ptr() *LipsyncResponseStatus {
	return &e
}
