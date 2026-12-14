package types

import (
	"fmt"
)

type PostCallWebhookDeliveryReason string

const (
	PostCallWebhookDeliveryReasonNotConfigured       PostCallWebhookDeliveryReason = "not_configured"
	PostCallWebhookDeliveryReasonWebhookDisabled     PostCallWebhookDeliveryReason = "webhook_disabled"
	PostCallWebhookDeliveryReasonWebhookAutoDisabled PostCallWebhookDeliveryReason = "webhook_auto_disabled"
	PostCallWebhookDeliveryReasonWebhookNotFound     PostCallWebhookDeliveryReason = "webhook_not_found"
	PostCallWebhookDeliveryReasonConfigurationError  PostCallWebhookDeliveryReason = "configuration_error"
	PostCallWebhookDeliveryReasonRedactionFailed     PostCallWebhookDeliveryReason = "redaction_failed"
	PostCallWebhookDeliveryReasonPersistentSession   PostCallWebhookDeliveryReason = "persistent_session"
	PostCallWebhookDeliveryReasonNoAudio             PostCallWebhookDeliveryReason = "no_audio"
	PostCallWebhookDeliveryReasonInternalError       PostCallWebhookDeliveryReason = "internal_error"
	PostCallWebhookDeliveryReasonTimeout             PostCallWebhookDeliveryReason = "timeout"
	PostCallWebhookDeliveryReasonConnectionError     PostCallWebhookDeliveryReason = "connection_error"
	PostCallWebhookDeliveryReasonHttpError           PostCallWebhookDeliveryReason = "http_error"
	PostCallWebhookDeliveryReasonRetryQueueFull      PostCallWebhookDeliveryReason = "retry_queue_full"
)

func NewPostCallWebhookDeliveryReasonFromString(s string) (PostCallWebhookDeliveryReason, error) {
	switch s {
	case "not_configured":
		return PostCallWebhookDeliveryReasonNotConfigured, nil
	case "webhook_disabled":
		return PostCallWebhookDeliveryReasonWebhookDisabled, nil
	case "webhook_auto_disabled":
		return PostCallWebhookDeliveryReasonWebhookAutoDisabled, nil
	case "webhook_not_found":
		return PostCallWebhookDeliveryReasonWebhookNotFound, nil
	case "configuration_error":
		return PostCallWebhookDeliveryReasonConfigurationError, nil
	case "redaction_failed":
		return PostCallWebhookDeliveryReasonRedactionFailed, nil
	case "persistent_session":
		return PostCallWebhookDeliveryReasonPersistentSession, nil
	case "no_audio":
		return PostCallWebhookDeliveryReasonNoAudio, nil
	case "internal_error":
		return PostCallWebhookDeliveryReasonInternalError, nil
	case "timeout":
		return PostCallWebhookDeliveryReasonTimeout, nil
	case "connection_error":
		return PostCallWebhookDeliveryReasonConnectionError, nil
	case "http_error":
		return PostCallWebhookDeliveryReasonHttpError, nil
	case "retry_queue_full":
		return PostCallWebhookDeliveryReasonRetryQueueFull, nil
	}
	var t PostCallWebhookDeliveryReason
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e PostCallWebhookDeliveryReason) Ptr() *PostCallWebhookDeliveryReason {
	return &e
}
