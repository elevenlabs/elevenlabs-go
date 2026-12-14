package types

import (
	"fmt"
)

// Only usable with Voice Changer v2 models. "speech" matches the source register to the voice; "singing" keeps the sung key (octave lock) and renders with the singing model.
type BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerMode string

const (
	BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerModeSpeech  BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerMode = "speech"
	BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerModeSinging BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerMode = "singing"
)

func NewBodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerModeFromString(s string) (BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerMode, error) {
	switch s {
	case "speech":
		return BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerModeSpeech, nil
	case "singing":
		return BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerModeSinging, nil
	}
	var t BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerMode
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerMode) Ptr() *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerMode {
	return &e
}
