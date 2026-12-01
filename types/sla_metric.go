package types

import (
	"fmt"
)

type SlaMetric string

const (
	SlaMetricFirstResponse SlaMetric = "first_response"
	SlaMetricResolution    SlaMetric = "resolution"
	SlaMetricNextResponse  SlaMetric = "next_response"
)

func NewSlaMetricFromString(s string) (SlaMetric, error) {
	switch s {
	case "first_response":
		return SlaMetricFirstResponse, nil
	case "resolution":
		return SlaMetricResolution, nil
	case "next_response":
		return SlaMetricNextResponse, nil
	}
	var t SlaMetric
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e SlaMetric) Ptr() *SlaMetric {
	return &e
}
