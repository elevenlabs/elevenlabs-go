package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketAiAgentAssigneeResponse struct {
	type_           string
	Id              string  `json:"id" xml:"id" required:"true"`
	Name            *string `json:"name" xml:"name" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TicketAiAgentAssigneeResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketAiAgentAssigneeResponse) GetName() (value *string) {
	if t == nil {
		return
	}
	return t.Name
}

func (t *TicketAiAgentAssigneeResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketAiAgentAssigneeResponse) SetName(name *string) {
	t.Name = name
}

func (t *TicketAiAgentAssigneeResponse) Type() string {
	return t.type_
}

func (t *TicketAiAgentAssigneeResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketAiAgentAssigneeResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketAiAgentAssigneeResponse to string"
	}
	return string(jsonData)
}

func (t *TicketAiAgentAssigneeResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "ai_agent" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "ai_agent", *literals.Type)
	}
	t.type_ = "ai_agent"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketAiAgentAssigneeResponse) MarshalJSON() ([]byte, error) {
	type embed TicketAiAgentAssigneeResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "ai_agent",
	}
	return json.Marshal(marshaler)
}
