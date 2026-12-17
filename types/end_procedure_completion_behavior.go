package types

import (
	"fmt"
)

type EndProcedureCompletionBehavior string

const (
	EndProcedureCompletionBehaviorContinue EndProcedureCompletionBehavior = "continue"
	EndProcedureCompletionBehaviorEndTurn  EndProcedureCompletionBehavior = "end_turn"
)

func NewEndProcedureCompletionBehaviorFromString(s string) (EndProcedureCompletionBehavior, error) {
	switch s {
	case "continue":
		return EndProcedureCompletionBehaviorContinue, nil
	case "end_turn":
		return EndProcedureCompletionBehaviorEndTurn, nil
	}
	var t EndProcedureCompletionBehavior
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e EndProcedureCompletionBehavior) Ptr() *EndProcedureCompletionBehavior {
	return &e
}
