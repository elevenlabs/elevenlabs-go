package types

import (
	"fmt"
)

type PostCallWebhookDeliveryStatus string

const (
	PostCallWebhookDeliveryStatusDelivered PostCallWebhookDeliveryStatus = "delivered"
	PostCallWebhookDeliveryStatusRetrying  PostCallWebhookDeliveryStatus = "retrying"
	PostCallWebhookDeliveryStatusFailed    PostCallWebhookDeliveryStatus = "failed"
	PostCallWebhookDeliveryStatusSkipped   PostCallWebhookDeliveryStatus = "skipped"
)

func NewPostCallWebhookDeliveryStatusFromString(s string) (PostCallWebhookDeliveryStatus, error) {
	switch s {
	case "delivered":
		return PostCallWebhookDeliveryStatusDelivered, nil
	case "retrying":
		return PostCallWebhookDeliveryStatusRetrying, nil
	case "failed":
		return PostCallWebhookDeliveryStatusFailed, nil
	case "skipped":
		return PostCallWebhookDeliveryStatusSkipped, nil
	}
	var t PostCallWebhookDeliveryStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e PostCallWebhookDeliveryStatus) Ptr() *PostCallWebhookDeliveryStatus {
	return &e
}
