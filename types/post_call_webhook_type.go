package types

import (
	"fmt"
)

type PostCallWebhookType string

const (
	PostCallWebhookTypeTranscript           PostCallWebhookType = "transcript"
	PostCallWebhookTypeUnredactedTranscript PostCallWebhookType = "unredacted_transcript"
	PostCallWebhookTypeAudio                PostCallWebhookType = "audio"
	PostCallWebhookTypeUnredactedAudio      PostCallWebhookType = "unredacted_audio"
)

func NewPostCallWebhookTypeFromString(s string) (PostCallWebhookType, error) {
	switch s {
	case "transcript":
		return PostCallWebhookTypeTranscript, nil
	case "unredacted_transcript":
		return PostCallWebhookTypeUnredactedTranscript, nil
	case "audio":
		return PostCallWebhookTypeAudio, nil
	case "unredacted_audio":
		return PostCallWebhookTypeUnredactedAudio, nil
	}
	var t PostCallWebhookType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e PostCallWebhookType) Ptr() *PostCallWebhookType {
	return &e
}
