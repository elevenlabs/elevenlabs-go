package types

import (
	"fmt"
)

type BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent string

const (
	BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentAmerican     BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent = "american"
	BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentBritish      BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent = "british"
	BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentAustralian   BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent = "australian"
	BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentCanadian     BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent = "canadian"
	BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentIndian       BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent = "indian"
	BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentNigerian     BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent = "nigerian"
	BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentScottish     BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent = "scottish"
	BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentSouthAfrican BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent = "south_african"
)

func NewBodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentFromString(s string) (BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent, error) {
	switch s {
	case "american":
		return BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentAmerican, nil
	case "british":
		return BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentBritish, nil
	case "australian":
		return BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentAustralian, nil
	case "canadian":
		return BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentCanadian, nil
	case "indian":
		return BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentIndian, nil
	case "nigerian":
		return BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentNigerian, nil
	case "scottish":
		return BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentScottish, nil
	case "south_african":
		return BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccentSouthAfrican, nil
	}
	var t BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent) Ptr() *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent {
	return &e
}
