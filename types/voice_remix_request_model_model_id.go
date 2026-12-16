package types

import (
	"fmt"
)

// Model to use for the remix. Possible values: eleven_ttv_v3, eleven_ttv_v4.
type VoiceRemixRequestModelModelId string

const (
	VoiceRemixRequestModelModelIdElevenTtvV3 VoiceRemixRequestModelModelId = "eleven_ttv_v3"
	VoiceRemixRequestModelModelIdElevenTtvV4 VoiceRemixRequestModelModelId = "eleven_ttv_v4"
)

func NewVoiceRemixRequestModelModelIdFromString(s string) (VoiceRemixRequestModelModelId, error) {
	switch s {
	case "eleven_ttv_v3":
		return VoiceRemixRequestModelModelIdElevenTtvV3, nil
	case "eleven_ttv_v4":
		return VoiceRemixRequestModelModelIdElevenTtvV4, nil
	}
	var t VoiceRemixRequestModelModelId
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e VoiceRemixRequestModelModelId) Ptr() *VoiceRemixRequestModelModelId {
	return &e
}
