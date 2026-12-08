package types

import (
	"fmt"
)

// The quality of the output image.
type GptImage26SunburstRequestQuality string

const (
	GptImage26SunburstRequestQualityLow    GptImage26SunburstRequestQuality = "low"
	GptImage26SunburstRequestQualityMedium GptImage26SunburstRequestQuality = "medium"
	GptImage26SunburstRequestQualityHigh   GptImage26SunburstRequestQuality = "high"
	GptImage26SunburstRequestQualityXhigh  GptImage26SunburstRequestQuality = "xhigh"
	GptImage26SunburstRequestQualityMax    GptImage26SunburstRequestQuality = "max"
)

func NewGptImage26SunburstRequestQualityFromString(s string) (GptImage26SunburstRequestQuality, error) {
	switch s {
	case "low":
		return GptImage26SunburstRequestQualityLow, nil
	case "medium":
		return GptImage26SunburstRequestQualityMedium, nil
	case "high":
		return GptImage26SunburstRequestQualityHigh, nil
	case "xhigh":
		return GptImage26SunburstRequestQualityXhigh, nil
	case "max":
		return GptImage26SunburstRequestQualityMax, nil
	}
	var t GptImage26SunburstRequestQuality
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e GptImage26SunburstRequestQuality) Ptr() *GptImage26SunburstRequestQuality {
	return &e
}
