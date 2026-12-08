package types

import (
	"fmt"
)

// The aspect ratio of the output image. With `auto`, the model picks an aspect ratio based on the inputs.
type GptImage26SunburstRequestAspectRatio string

const (
	GptImage26SunburstRequestAspectRatioAuto   GptImage26SunburstRequestAspectRatio = "auto"
	GptImage26SunburstRequestAspectRatioOne1   GptImage26SunburstRequestAspectRatio = "1:1"
	GptImage26SunburstRequestAspectRatioFour5  GptImage26SunburstRequestAspectRatio = "4:5"
	GptImage26SunburstRequestAspectRatioFive4  GptImage26SunburstRequestAspectRatio = "5:4"
	GptImage26SunburstRequestAspectRatioThree4 GptImage26SunburstRequestAspectRatio = "3:4"
	GptImage26SunburstRequestAspectRatioFour3  GptImage26SunburstRequestAspectRatio = "4:3"
	GptImage26SunburstRequestAspectRatioTwo3   GptImage26SunburstRequestAspectRatio = "2:3"
	GptImage26SunburstRequestAspectRatioThree2 GptImage26SunburstRequestAspectRatio = "3:2"
	GptImage26SunburstRequestAspectRatioOne2   GptImage26SunburstRequestAspectRatio = "1:2"
	GptImage26SunburstRequestAspectRatioTwo1   GptImage26SunburstRequestAspectRatio = "2:1"
	GptImage26SunburstRequestAspectRatioNine16 GptImage26SunburstRequestAspectRatio = "9:16"
	GptImage26SunburstRequestAspectRatioOne69  GptImage26SunburstRequestAspectRatio = "16:9"
	GptImage26SunburstRequestAspectRatioTwo19  GptImage26SunburstRequestAspectRatio = "21:9"
	GptImage26SunburstRequestAspectRatioOne3   GptImage26SunburstRequestAspectRatio = "1:3"
	GptImage26SunburstRequestAspectRatioThree1 GptImage26SunburstRequestAspectRatio = "3:1"
)

func NewGptImage26SunburstRequestAspectRatioFromString(s string) (GptImage26SunburstRequestAspectRatio, error) {
	switch s {
	case "auto":
		return GptImage26SunburstRequestAspectRatioAuto, nil
	case "1:1":
		return GptImage26SunburstRequestAspectRatioOne1, nil
	case "4:5":
		return GptImage26SunburstRequestAspectRatioFour5, nil
	case "5:4":
		return GptImage26SunburstRequestAspectRatioFive4, nil
	case "3:4":
		return GptImage26SunburstRequestAspectRatioThree4, nil
	case "4:3":
		return GptImage26SunburstRequestAspectRatioFour3, nil
	case "2:3":
		return GptImage26SunburstRequestAspectRatioTwo3, nil
	case "3:2":
		return GptImage26SunburstRequestAspectRatioThree2, nil
	case "1:2":
		return GptImage26SunburstRequestAspectRatioOne2, nil
	case "2:1":
		return GptImage26SunburstRequestAspectRatioTwo1, nil
	case "9:16":
		return GptImage26SunburstRequestAspectRatioNine16, nil
	case "16:9":
		return GptImage26SunburstRequestAspectRatioOne69, nil
	case "21:9":
		return GptImage26SunburstRequestAspectRatioTwo19, nil
	case "1:3":
		return GptImage26SunburstRequestAspectRatioOne3, nil
	case "3:1":
		return GptImage26SunburstRequestAspectRatioThree1, nil
	}
	var t GptImage26SunburstRequestAspectRatio
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e GptImage26SunburstRequestAspectRatio) Ptr() *GptImage26SunburstRequestAspectRatio {
	return &e
}
