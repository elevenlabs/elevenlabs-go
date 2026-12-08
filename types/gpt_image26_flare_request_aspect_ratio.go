package types

import (
	"fmt"
)

// The aspect ratio of the output image. With `auto`, the model picks an aspect ratio based on the inputs.
type GptImage26FlareRequestAspectRatio string

const (
	GptImage26FlareRequestAspectRatioAuto   GptImage26FlareRequestAspectRatio = "auto"
	GptImage26FlareRequestAspectRatioOne1   GptImage26FlareRequestAspectRatio = "1:1"
	GptImage26FlareRequestAspectRatioFour5  GptImage26FlareRequestAspectRatio = "4:5"
	GptImage26FlareRequestAspectRatioFive4  GptImage26FlareRequestAspectRatio = "5:4"
	GptImage26FlareRequestAspectRatioThree4 GptImage26FlareRequestAspectRatio = "3:4"
	GptImage26FlareRequestAspectRatioFour3  GptImage26FlareRequestAspectRatio = "4:3"
	GptImage26FlareRequestAspectRatioTwo3   GptImage26FlareRequestAspectRatio = "2:3"
	GptImage26FlareRequestAspectRatioThree2 GptImage26FlareRequestAspectRatio = "3:2"
	GptImage26FlareRequestAspectRatioOne2   GptImage26FlareRequestAspectRatio = "1:2"
	GptImage26FlareRequestAspectRatioTwo1   GptImage26FlareRequestAspectRatio = "2:1"
	GptImage26FlareRequestAspectRatioNine16 GptImage26FlareRequestAspectRatio = "9:16"
	GptImage26FlareRequestAspectRatioOne69  GptImage26FlareRequestAspectRatio = "16:9"
	GptImage26FlareRequestAspectRatioTwo19  GptImage26FlareRequestAspectRatio = "21:9"
	GptImage26FlareRequestAspectRatioOne3   GptImage26FlareRequestAspectRatio = "1:3"
	GptImage26FlareRequestAspectRatioThree1 GptImage26FlareRequestAspectRatio = "3:1"
)

func NewGptImage26FlareRequestAspectRatioFromString(s string) (GptImage26FlareRequestAspectRatio, error) {
	switch s {
	case "auto":
		return GptImage26FlareRequestAspectRatioAuto, nil
	case "1:1":
		return GptImage26FlareRequestAspectRatioOne1, nil
	case "4:5":
		return GptImage26FlareRequestAspectRatioFour5, nil
	case "5:4":
		return GptImage26FlareRequestAspectRatioFive4, nil
	case "3:4":
		return GptImage26FlareRequestAspectRatioThree4, nil
	case "4:3":
		return GptImage26FlareRequestAspectRatioFour3, nil
	case "2:3":
		return GptImage26FlareRequestAspectRatioTwo3, nil
	case "3:2":
		return GptImage26FlareRequestAspectRatioThree2, nil
	case "1:2":
		return GptImage26FlareRequestAspectRatioOne2, nil
	case "2:1":
		return GptImage26FlareRequestAspectRatioTwo1, nil
	case "9:16":
		return GptImage26FlareRequestAspectRatioNine16, nil
	case "16:9":
		return GptImage26FlareRequestAspectRatioOne69, nil
	case "21:9":
		return GptImage26FlareRequestAspectRatioTwo19, nil
	case "1:3":
		return GptImage26FlareRequestAspectRatioOne3, nil
	case "3:1":
		return GptImage26FlareRequestAspectRatioThree1, nil
	}
	var t GptImage26FlareRequestAspectRatio
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e GptImage26FlareRequestAspectRatio) Ptr() *GptImage26FlareRequestAspectRatio {
	return &e
}
