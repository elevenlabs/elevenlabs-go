package types

import (
	"fmt"
)

type WidgetLayout string

const (
	WidgetLayoutDefault   WidgetLayout = "default"
	WidgetLayoutSidePanel WidgetLayout = "side-panel"
)

func NewWidgetLayoutFromString(s string) (WidgetLayout, error) {
	switch s {
	case "default":
		return WidgetLayoutDefault, nil
	case "side-panel":
		return WidgetLayoutSidePanel, nil
	}
	var t WidgetLayout
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e WidgetLayout) Ptr() *WidgetLayout {
	return &e
}
