package types

import (
	"fmt"
)

type UsageChannel string

const (
	UsageChannelPhone       UsageChannel = "phone"
	UsageChannelWebVoice    UsageChannel = "web_voice"
	UsageChannelHumanFirst  UsageChannel = "human_first"
	UsageChannelChatMessage UsageChannel = "chat_message"
)

func NewUsageChannelFromString(s string) (UsageChannel, error) {
	switch s {
	case "phone":
		return UsageChannelPhone, nil
	case "web_voice":
		return UsageChannelWebVoice, nil
	case "human_first":
		return UsageChannelHumanFirst, nil
	case "chat_message":
		return UsageChannelChatMessage, nil
	}
	var t UsageChannel
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e UsageChannel) Ptr() *UsageChannel {
	return &e
}
