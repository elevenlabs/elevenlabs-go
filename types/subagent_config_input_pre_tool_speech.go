package types

import (
	"fmt"
)

// Whether the agent says a short line before it runs a sub-agent. 'force' always asks it to, 'off' never does.
type SubagentConfigInputPreToolSpeech string

const (
	SubagentConfigInputPreToolSpeechForce SubagentConfigInputPreToolSpeech = "force"
	SubagentConfigInputPreToolSpeechOff   SubagentConfigInputPreToolSpeech = "off"
)

func NewSubagentConfigInputPreToolSpeechFromString(s string) (SubagentConfigInputPreToolSpeech, error) {
	switch s {
	case "force":
		return SubagentConfigInputPreToolSpeechForce, nil
	case "off":
		return SubagentConfigInputPreToolSpeechOff, nil
	}
	var t SubagentConfigInputPreToolSpeech
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e SubagentConfigInputPreToolSpeech) Ptr() *SubagentConfigInputPreToolSpeech {
	return &e
}
