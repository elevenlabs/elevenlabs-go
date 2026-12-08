package types

import (
	"fmt"
)

// Speech-to-text model used to transcribe the source audio. 'scribe_v3_live_medical' improves accuracy on medical terminology.
type TranslationRealtimeSttModelId string

const (
	TranslationRealtimeSttModelIdScribeV3Live        TranslationRealtimeSttModelId = "scribe_v3_live"
	TranslationRealtimeSttModelIdScribeV3LiveMedical TranslationRealtimeSttModelId = "scribe_v3_live_medical"
)

func NewTranslationRealtimeSttModelIdFromString(s string) (TranslationRealtimeSttModelId, error) {
	switch s {
	case "scribe_v3_live":
		return TranslationRealtimeSttModelIdScribeV3Live, nil
	case "scribe_v3_live_medical":
		return TranslationRealtimeSttModelIdScribeV3LiveMedical, nil
	}
	var t TranslationRealtimeSttModelId
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e TranslationRealtimeSttModelId) Ptr() *TranslationRealtimeSttModelId {
	return &e
}
