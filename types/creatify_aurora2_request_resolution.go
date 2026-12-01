package types

import (
	"fmt"
)

// The resolution of the output video.
type CreatifyAurora2RequestResolution string

const (
	CreatifyAurora2RequestResolutionFour80P  CreatifyAurora2RequestResolution = "480p"
	CreatifyAurora2RequestResolutionSeven20P CreatifyAurora2RequestResolution = "720p"
	CreatifyAurora2RequestResolutionOne080P  CreatifyAurora2RequestResolution = "1080p"
	CreatifyAurora2RequestResolutionTwoK     CreatifyAurora2RequestResolution = "2K"
)

func NewCreatifyAurora2RequestResolutionFromString(s string) (CreatifyAurora2RequestResolution, error) {
	switch s {
	case "480p":
		return CreatifyAurora2RequestResolutionFour80P, nil
	case "720p":
		return CreatifyAurora2RequestResolutionSeven20P, nil
	case "1080p":
		return CreatifyAurora2RequestResolutionOne080P, nil
	case "2K":
		return CreatifyAurora2RequestResolutionTwoK, nil
	}
	var t CreatifyAurora2RequestResolution
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e CreatifyAurora2RequestResolution) Ptr() *CreatifyAurora2RequestResolution {
	return &e
}
