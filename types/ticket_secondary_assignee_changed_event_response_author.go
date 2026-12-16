package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type TicketSecondaryAssigneeChangedEventResponseAuthor struct {
	Type       string
	AiAgent    *TicketEventAiAgentAuthorResponse
	HumanAgent *TicketEventHumanAgentAuthorResponse
	Requester  *TicketEventRequesterAuthorResponse
	ThirdParty *TicketEventThirdPartyAuthorResponse
}

func (t *TicketSecondaryAssigneeChangedEventResponseAuthor) GetAiAgent() *TicketEventAiAgentAuthorResponse {
	if t == nil {
		return nil
	}
	if t.AiAgent == nil {
		return nil
	}
	return t.AiAgent
}

func (t *TicketSecondaryAssigneeChangedEventResponseAuthor) GetHumanAgent() *TicketEventHumanAgentAuthorResponse {
	if t == nil {
		return nil
	}
	if t.HumanAgent == nil {
		return nil
	}
	return t.HumanAgent
}

func (t *TicketSecondaryAssigneeChangedEventResponseAuthor) GetRequester() *TicketEventRequesterAuthorResponse {
	if t == nil {
		return nil
	}
	if t.Requester == nil {
		return nil
	}
	return t.Requester
}

func (t *TicketSecondaryAssigneeChangedEventResponseAuthor) GetThirdParty() *TicketEventThirdPartyAuthorResponse {
	if t == nil {
		return nil
	}
	if t.ThirdParty == nil {
		return nil
	}
	return t.ThirdParty
}

func (t *TicketSecondaryAssigneeChangedEventResponseAuthor) GetType() string {
	if t == nil {
		return ""
	}
	return t.Type
}

func (t *TicketSecondaryAssigneeChangedEventResponseAuthor) UnmarshalJSON(data []byte) error {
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
		value := new(TicketEventAiAgentAuthorResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		t.AiAgent = value
	case "human_agent":
		value := new(TicketEventHumanAgentAuthorResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		t.HumanAgent = value
	case "requester":
		value := new(TicketEventRequesterAuthorResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		t.Requester = value
	case "third_party":
		value := new(TicketEventThirdPartyAuthorResponse)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		t.ThirdParty = value
	}
	return nil
}

func (t TicketSecondaryAssigneeChangedEventResponseAuthor) MarshalJSON() ([]byte, error) {
	if err := t.validate(); err != nil {
		return nil, err
	}
	if t.AiAgent != nil {
		return internal.MarshalJSONWithDiscriminant(t.AiAgent, "type", "ai_agent")
	}
	if t.HumanAgent != nil {
		return internal.MarshalJSONWithDiscriminant(t.HumanAgent, "type", "human_agent")
	}
	if t.Requester != nil {
		return internal.MarshalJSONWithDiscriminant(t.Requester, "type", "requester")
	}
	if t.ThirdParty != nil {
		return internal.MarshalJSONWithDiscriminant(t.ThirdParty, "type", "third_party")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", t)
}

type TicketSecondaryAssigneeChangedEventResponseAuthorVisitor interface {
	VisitAiAgent(*TicketEventAiAgentAuthorResponse) error
	VisitHumanAgent(*TicketEventHumanAgentAuthorResponse) error
	VisitRequester(*TicketEventRequesterAuthorResponse) error
	VisitThirdParty(*TicketEventThirdPartyAuthorResponse) error
}

func (t *TicketSecondaryAssigneeChangedEventResponseAuthor) Accept(visitor TicketSecondaryAssigneeChangedEventResponseAuthorVisitor) error {
	if t.AiAgent != nil {
		return visitor.VisitAiAgent(t.AiAgent)
	}
	if t.HumanAgent != nil {
		return visitor.VisitHumanAgent(t.HumanAgent)
	}
	if t.Requester != nil {
		return visitor.VisitRequester(t.Requester)
	}
	if t.ThirdParty != nil {
		return visitor.VisitThirdParty(t.ThirdParty)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", t)
}

func (t *TicketSecondaryAssigneeChangedEventResponseAuthor) validate() error {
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
	if t.Requester != nil {
		fields = append(fields, "requester")
	}
	if t.ThirdParty != nil {
		fields = append(fields, "third_party")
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
