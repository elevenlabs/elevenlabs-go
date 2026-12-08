package types

import (
	"fmt"
)

// The resolution of the output image.
type GptImage26SunburstRequestResolution string

const (
	GptImage26SunburstRequestResolutionOneK  GptImage26SunburstRequestResolution = "1K"
	GptImage26SunburstRequestResolutionTwoK  GptImage26SunburstRequestResolution = "2K"
	GptImage26SunburstRequestResolutionFourK GptImage26SunburstRequestResolution = "4K"
)

func NewGptImage26SunburstRequestResolutionFromString(s string) (GptImage26SunburstRequestResolution, error) {
	switch s {
	case "1K":
		return GptImage26SunburstRequestResolutionOneK, nil
	case "2K":
		return GptImage26SunburstRequestResolutionTwoK, nil
	case "4K":
		return GptImage26SunburstRequestResolutionFourK, nil
	}
	var t GptImage26SunburstRequestResolution
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e GptImage26SunburstRequestResolution) Ptr() *GptImage26SunburstRequestResolution {
	return &e
}
