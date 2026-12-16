package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketEventThirdPartyAuthorResponse struct {
	Id              string  `json:"id" xml:"id" required:"true"`
	FirstName       *string `json:"first_name" xml:"first_name" required:"true"`
	LastName        *string `json:"last_name" xml:"last_name" required:"true"`
	FullName        *string `json:"full_name" xml:"full_name" required:"true"`
	Email           *string `json:"email" xml:"email" required:"true"`
	type_           string
	extraProperties map[string]interface{}
}

func (t *TicketEventThirdPartyAuthorResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketEventThirdPartyAuthorResponse) GetFirstName() (value *string) {
	if t == nil {
		return
	}
	return t.FirstName
}

func (t *TicketEventThirdPartyAuthorResponse) GetLastName() (value *string) {
	if t == nil {
		return
	}
	return t.LastName
}

func (t *TicketEventThirdPartyAuthorResponse) GetFullName() (value *string) {
	if t == nil {
		return
	}
	return t.FullName
}

func (t *TicketEventThirdPartyAuthorResponse) GetEmail() (value *string) {
	if t == nil {
		return
	}
	return t.Email
}

func (t *TicketEventThirdPartyAuthorResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketEventThirdPartyAuthorResponse) SetFirstName(firstName *string) {
	t.FirstName = firstName
}

func (t *TicketEventThirdPartyAuthorResponse) SetLastName(lastName *string) {
	t.LastName = lastName
}

func (t *TicketEventThirdPartyAuthorResponse) SetFullName(fullName *string) {
	t.FullName = fullName
}

func (t *TicketEventThirdPartyAuthorResponse) SetEmail(email *string) {
	t.Email = email
}

func (t *TicketEventThirdPartyAuthorResponse) Type() string {
	return t.type_
}

func (t *TicketEventThirdPartyAuthorResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketEventThirdPartyAuthorResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketEventThirdPartyAuthorResponse to string"
	}
	return string(jsonData)
}

func (t *TicketEventThirdPartyAuthorResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "third_party" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "third_party", *literals.Type)
	}
	t.type_ = "third_party"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketEventThirdPartyAuthorResponse) MarshalJSON() ([]byte, error) {
	type embed TicketEventThirdPartyAuthorResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "third_party",
	}
	return json.Marshal(marshaler)
}
