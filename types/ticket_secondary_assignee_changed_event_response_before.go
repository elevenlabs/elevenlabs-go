package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type TicketSecondaryAssigneeChangedEventResponseBefore struct {
	Type       string
	AiAgent    *TicketAiAgentAssigneeResponse
	HumanAgent *TicketHumanAgentAssigneeResponse
}

func (t *TicketSecondaryAssigneeChangedEventResponseBefore) GetAiAgent() *TicketAiAgentAssigneeResponse {
	if t == nil {
		return nil
	}
	if t.AiAgent == nil {
		return nil
	}
	return t.AiAgent
}

func (t *TicketSecondaryAssigneeChangedEventResponseBefore) GetHumanAgent() *TicketHumanAgentAssigneeResponse {
	if t == nil {
		return nil
	}
	if t.HumanAgent == nil {
		return nil
	}
	return t.HumanAgent
}

func (t *TicketSecondaryAssigneeChangedEventResponseBefore) GetType() string {
	if t == nil {
		return ""
	}
	return t.Type
}

func (t *TicketSecondaryAssigneeChangedEventResponseBefore) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	t.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", t)
	}
	switch unmarshaler.Type {
	case "ai_agent":
		value := new(TicketAiAgentAssigneeResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		t.AiAgent = value
	case "human_agent":
		value := new(TicketHumanAgentAssigneeResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		t.HumanAgent = value
	}
	return nil
}

func (t TicketSecondaryAssigneeChangedEventResponseBefore) MarshalJSON() ([]byte, error) {
	if err := t.validate(); err != nil {
		return nil, err
	}
	if t.AiAgent != nil {
		return internal.MarshalJSONWithDiscriminant(t.AiAgent, "type", "ai_agent")
	}
	if t.HumanAgent != nil {
		return internal.MarshalJSONWithDiscriminant(t.HumanAgent, "type", "human_agent")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", t)
}

type TicketSecondaryAssigneeChangedEventResponseBeforeVisitor interface {
	VisitAiAgent(*TicketAiAgentAssigneeResponse) error
	VisitHumanAgent(*TicketHumanAgentAssigneeResponse) error
}

func (t *TicketSecondaryAssigneeChangedEventResponseBefore) Accept(visitor TicketSecondaryAssigneeChangedEventResponseBeforeVisitor) error {
	if t.AiAgent != nil {
		return visitor.VisitAiAgent(t.AiAgent)
	}
	if t.HumanAgent != nil {
		return visitor.VisitHumanAgent(t.HumanAgent)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", t)
}

func (t *TicketSecondaryAssigneeChangedEventResponseBefore) validate() error {
	if t == nil {
		return fmt.Errorf("type %T is nil", t)
	}
	var fields []string
	if t.AiAgent != nil {
		fields = append(fields, "ai_agent")
	}
	if t.HumanAgent != nil {
		fields = append(fields, "human_agent")
	}
	if len(fields) == 0 {
		if t.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", t, t.Type)
		}
		return fmt.Errorf("type %T is empty", t)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", t, fields)
	}
	if t.Type != "" {
		field := fields[0]
		if t.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				t,
				t.Type,
				t,
			)
		}
	}
	return nil
}
