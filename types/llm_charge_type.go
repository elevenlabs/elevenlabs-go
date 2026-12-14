package types

import (
	"fmt"
)

type LlmChargeType string

const (
	LlmChargeTypeLlmInputTokens           LlmChargeType = "llm_input_tokens"
	LlmChargeTypeLlmOutputTokens          LlmChargeType = "llm_output_tokens"
	LlmChargeTypeLlmInputCacheReadTokens  LlmChargeType = "llm_input_cache_read_tokens"
	LlmChargeTypeLlmInputCacheWriteTokens LlmChargeType = "llm_input_cache_write_tokens"
)

func NewLlmChargeTypeFromString(s string) (LlmChargeType, error) {
	switch s {
	case "llm_input_tokens":
		return LlmChargeTypeLlmInputTokens, nil
	case "llm_output_tokens":
		return LlmChargeTypeLlmOutputTokens, nil
	case "llm_input_cache_read_tokens":
		return LlmChargeTypeLlmInputCacheReadTokens, nil
	case "llm_input_cache_write_tokens":
		return LlmChargeTypeLlmInputCacheWriteTokens, nil
	}
	var t LlmChargeType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e LlmChargeType) Ptr() *LlmChargeType {
	return &e
}
