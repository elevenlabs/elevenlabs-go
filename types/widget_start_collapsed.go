package types

import (
	"fmt"
)

type WidgetStartCollapsed string

const (
	WidgetStartCollapsedNever  WidgetStartCollapsed = "never"
	WidgetStartCollapsedMobile WidgetStartCollapsed = "mobile"
	WidgetStartCollapsedAlways WidgetStartCollapsed = "always"
)

func NewWidgetStartCollapsedFromString(s string) (WidgetStartCollapsed, error) {
	switch s {
	case "never":
		return WidgetStartCollapsedNever, nil
	case "mobile":
		return WidgetStartCollapsedMobile, nil
	case "always":
		return WidgetStartCollapsedAlways, nil
	}
	var t WidgetStartCollapsed
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e WidgetStartCollapsed) Ptr() *WidgetStartCollapsed {
	return &e
}
