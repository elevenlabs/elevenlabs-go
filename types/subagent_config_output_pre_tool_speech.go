package types

import (
	"fmt"
)

// Whether the agent says a short line before it runs a sub-agent. 'force' always asks it to, 'off' never does.
type SubagentConfigOutputPreToolSpeech string

const (
	SubagentConfigOutputPreToolSpeechForce SubagentConfigOutputPreToolSpeech = "force"
	SubagentConfigOutputPreToolSpeechOff   SubagentConfigOutputPreToolSpeech = "off"
)

func NewSubagentConfigOutputPreToolSpeechFromString(s string) (SubagentConfigOutputPreToolSpeech, error) {
	switch s {
	case "force":
		return SubagentConfigOutputPreToolSpeechForce, nil
	case "off":
		return SubagentConfigOutputPreToolSpeechOff, nil
	}
	var t SubagentConfigOutputPreToolSpeech
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e SubagentConfigOutputPreToolSpeech) Ptr() *SubagentConfigOutputPreToolSpeech {
	return &e
}
