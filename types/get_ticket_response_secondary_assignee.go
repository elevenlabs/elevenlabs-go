package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type GetTicketResponseSecondaryAssignee struct {
	Type       string
	AiAgent    *TicketAiAgentAssigneeResponse
	HumanAgent *TicketHumanAgentAssigneeResponse
}

func (g *GetTicketResponseSecondaryAssignee) GetAiAgent() *TicketAiAgentAssigneeResponse {
	if g == nil {
		return nil
	}
	if g.AiAgent == nil {
		return nil
	}
	return g.AiAgent
}

func (g *GetTicketResponseSecondaryAssignee) GetHumanAgent() *TicketHumanAgentAssigneeResponse {
	if g == nil {
		return nil
	}
	if g.HumanAgent == nil {
		return nil
	}
	return g.HumanAgent
}

func (g *GetTicketResponseSecondaryAssignee) GetType() string {
	if g == nil {
		return ""
	}
	return g.Type
}

func (g *GetTicketResponseSecondaryAssignee) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	g.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", g)
	}
	switch unmarshaler.Type {
	case "ai_agent":
		value := new(TicketAiAgentAssigneeResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.AiAgent = value
	case "human_agent":
		value := new(TicketHumanAgentAssigneeResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		g.HumanAgent = value
	}
	return nil
}

func (g GetTicketResponseSecondaryAssignee) MarshalJSON() ([]byte, error) {
	if err := g.validate(); err != nil {
		return nil, err
	}
	if g.AiAgent != nil {
		return internal.MarshalJSONWithDiscriminant(g.AiAgent, "type", "ai_agent")
	}
	if g.HumanAgent != nil {
		return internal.MarshalJSONWithDiscriminant(g.HumanAgent, "type", "human_agent")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", g)
}

type GetTicketResponseSecondaryAssigneeVisitor interface {
	VisitAiAgent(*TicketAiAgentAssigneeResponse) error
	VisitHumanAgent(*TicketHumanAgentAssigneeResponse) error
}

func (g *GetTicketResponseSecondaryAssignee) Accept(visitor GetTicketResponseSecondaryAssigneeVisitor) error {
	if g.AiAgent != nil {
		return visitor.VisitAiAgent(g.AiAgent)
	}
	if g.HumanAgent != nil {
		return visitor.VisitHumanAgent(g.HumanAgent)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", g)
}

func (g *GetTicketResponseSecondaryAssignee) validate() error {
	if g == nil {
		return fmt.Errorf("type %T is nil", g)
	}
	var fields []string
	if g.AiAgent != nil {
		fields = append(fields, "ai_agent")
	}
	if g.HumanAgent != nil {
		fields = append(fields, "human_agent")
	}
	if len(fields) == 0 {
		if g.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", g, g.Type)
		}
		return fmt.Errorf("type %T is empty", g)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", g, fields)
	}
	if g.Type != "" {
		field := fields[0]
		if g.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				g,
				g.Type,
				g,
			)
		}
	}
	return nil
}
