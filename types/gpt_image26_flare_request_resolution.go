package types

import (
	"fmt"
)

// The resolution of the output image.
type GptImage26FlareRequestResolution string

const (
	GptImage26FlareRequestResolutionOneK  GptImage26FlareRequestResolution = "1K"
	GptImage26FlareRequestResolutionTwoK  GptImage26FlareRequestResolution = "2K"
	GptImage26FlareRequestResolutionFourK GptImage26FlareRequestResolution = "4K"
)

func NewGptImage26FlareRequestResolutionFromString(s string) (GptImage26FlareRequestResolution, error) {
	switch s {
	case "1K":
		return GptImage26FlareRequestResolutionOneK, nil
	case "2K":
		return GptImage26FlareRequestResolutionTwoK, nil
	case "4K":
		return GptImage26FlareRequestResolutionFourK, nil
	}
	var t GptImage26FlareRequestResolution
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e GptImage26FlareRequestResolution) Ptr() *GptImage26FlareRequestResolution {
	return &e
}
