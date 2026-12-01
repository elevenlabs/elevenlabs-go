package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketEventAiAgentAuthorResponse struct {
	type_           string
	Id              string  `json:"id" xml:"id" required:"true"`
	Name            *string `json:"name" xml:"name" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TicketEventAiAgentAuthorResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketEventAiAgentAuthorResponse) GetName() (value *string) {
	if t == nil {
		return
	}
	return t.Name
}

func (t *TicketEventAiAgentAuthorResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketEventAiAgentAuthorResponse) SetName(name *string) {
	t.Name = name
}

func (t *TicketEventAiAgentAuthorResponse) Type() string {
	return t.type_
}

func (t *TicketEventAiAgentAuthorResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketEventAiAgentAuthorResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketEventAiAgentAuthorResponse to string"
	}
	return string(jsonData)
}

func (t *TicketEventAiAgentAuthorResponse) UnmarshalJSON(data []byte) error {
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

func (t *TicketEventAiAgentAuthorResponse) MarshalJSON() ([]byte, error) {
	type embed TicketEventAiAgentAuthorResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "ai_agent",
	}
	return json.Marshal(marshaler)
}
