package types

import (
	"fmt"
)

// The quality of the output image.
type GptImage26FlareRequestQuality string

const (
	GptImage26FlareRequestQualityLow    GptImage26FlareRequestQuality = "low"
	GptImage26FlareRequestQualityMedium GptImage26FlareRequestQuality = "medium"
	GptImage26FlareRequestQualityHigh   GptImage26FlareRequestQuality = "high"
	GptImage26FlareRequestQualityXhigh  GptImage26FlareRequestQuality = "xhigh"
	GptImage26FlareRequestQualityMax    GptImage26FlareRequestQuality = "max"
)

func NewGptImage26FlareRequestQualityFromString(s string) (GptImage26FlareRequestQuality, error) {
	switch s {
	case "low":
		return GptImage26FlareRequestQualityLow, nil
	case "medium":
		return GptImage26FlareRequestQualityMedium, nil
	case "high":
		return GptImage26FlareRequestQualityHigh, nil
	case "xhigh":
		return GptImage26FlareRequestQualityXhigh, nil
	case "max":
		return GptImage26FlareRequestQualityMax, nil
	}
	var t GptImage26FlareRequestQuality
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e GptImage26FlareRequestQuality) Ptr() *GptImage26FlareRequestQuality {
	return &e
}
