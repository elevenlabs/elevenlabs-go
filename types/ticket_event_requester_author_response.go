package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketEventRequesterAuthorResponse struct {
	Id              *string `json:"id" xml:"id" required:"true"`
	FirstName       *string `json:"first_name" xml:"first_name" required:"true"`
	LastName        *string `json:"last_name" xml:"last_name" required:"true"`
	FullName        *string `json:"full_name" xml:"full_name" required:"true"`
	Email           *string `json:"email" xml:"email" required:"true"`
	type_           string
	extraProperties map[string]interface{}
}

func (t *TicketEventRequesterAuthorResponse) GetId() (value *string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketEventRequesterAuthorResponse) GetFirstName() (value *string) {
	if t == nil {
		return
	}
	return t.FirstName
}

func (t *TicketEventRequesterAuthorResponse) GetLastName() (value *string) {
	if t == nil {
		return
	}
	return t.LastName
}

func (t *TicketEventRequesterAuthorResponse) GetFullName() (value *string) {
	if t == nil {
		return
	}
	return t.FullName
}

func (t *TicketEventRequesterAuthorResponse) GetEmail() (value *string) {
	if t == nil {
		return
	}
	return t.Email
}

func (t *TicketEventRequesterAuthorResponse) SetId(id *string) {
	t.Id = id
}

func (t *TicketEventRequesterAuthorResponse) SetFirstName(firstName *string) {
	t.FirstName = firstName
}

func (t *TicketEventRequesterAuthorResponse) SetLastName(lastName *string) {
	t.LastName = lastName
}

func (t *TicketEventRequesterAuthorResponse) SetFullName(fullName *string) {
	t.FullName = fullName
}

func (t *TicketEventRequesterAuthorResponse) SetEmail(email *string) {
	t.Email = email
}

func (t *TicketEventRequesterAuthorResponse) Type() string {
	return t.type_
}

func (t *TicketEventRequesterAuthorResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketEventRequesterAuthorResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketEventRequesterAuthorResponse to string"
	}
	return string(jsonData)
}

func (t *TicketEventRequesterAuthorResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "requester" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "requester", *literals.Type)
	}
	t.type_ = "requester"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketEventRequesterAuthorResponse) MarshalJSON() ([]byte, error) {
	type embed TicketEventRequesterAuthorResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "requester",
	}
	return json.Marshal(marshaler)
}
