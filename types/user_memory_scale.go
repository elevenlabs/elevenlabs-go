package types

import (
	"fmt"
)

// How much of a user's history an agent carries into the prompt.
type UserMemoryScale string

const (
	UserMemoryScaleMinimal  UserMemoryScale = "minimal"
	UserMemoryScaleBalanced UserMemoryScale = "balanced"
	UserMemoryScaleMaximum  UserMemoryScale = "maximum"
)

func NewUserMemoryScaleFromString(s string) (UserMemoryScale, error) {
	switch s {
	case "minimal":
		return UserMemoryScaleMinimal, nil
	case "balanced":
		return UserMemoryScaleBalanced, nil
	case "maximum":
		return UserMemoryScaleMaximum, nil
	}
	var t UserMemoryScale
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e UserMemoryScale) Ptr() *UserMemoryScale {
	return &e
}
