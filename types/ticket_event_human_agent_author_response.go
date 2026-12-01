package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketEventHumanAgentAuthorResponse struct {
	type_           string
	Id              string  `json:"id" xml:"id" required:"true"`
	Name            *string `json:"name" xml:"name" required:"true"`
	Email           *string `json:"email" xml:"email" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TicketEventHumanAgentAuthorResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketEventHumanAgentAuthorResponse) GetName() (value *string) {
	if t == nil {
		return
	}
	return t.Name
}

func (t *TicketEventHumanAgentAuthorResponse) GetEmail() (value *string) {
	if t == nil {
		return
	}
	return t.Email
}

func (t *TicketEventHumanAgentAuthorResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketEventHumanAgentAuthorResponse) SetName(name *string) {
	t.Name = name
}

func (t *TicketEventHumanAgentAuthorResponse) SetEmail(email *string) {
	t.Email = email
}

func (t *TicketEventHumanAgentAuthorResponse) Type() string {
	return t.type_
}

func (t *TicketEventHumanAgentAuthorResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketEventHumanAgentAuthorResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketEventHumanAgentAuthorResponse to string"
	}
	return string(jsonData)
}

func (t *TicketEventHumanAgentAuthorResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "human_agent" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "human_agent", *literals.Type)
	}
	t.type_ = "human_agent"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketEventHumanAgentAuthorResponse) MarshalJSON() ([]byte, error) {
	type embed TicketEventHumanAgentAuthorResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "human_agent",
	}
	return json.Marshal(marshaler)
}
