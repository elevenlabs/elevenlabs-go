package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketRequesterResponse struct {
	Id              string  `json:"id" xml:"id" required:"true"`
	FirstName       *string `json:"first_name" xml:"first_name" required:"true"`
	LastName        *string `json:"last_name" xml:"last_name" required:"true"`
	FullName        *string `json:"full_name" xml:"full_name" required:"true"`
	Email           *string `json:"email" xml:"email" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TicketRequesterResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketRequesterResponse) GetFirstName() (value *string) {
	if t == nil {
		return
	}
	return t.FirstName
}

func (t *TicketRequesterResponse) GetLastName() (value *string) {
	if t == nil {
		return
	}
	return t.LastName
}

func (t *TicketRequesterResponse) GetFullName() (value *string) {
	if t == nil {
		return
	}
	return t.FullName
}

func (t *TicketRequesterResponse) GetEmail() (value *string) {
	if t == nil {
		return
	}
	return t.Email
}

func (t *TicketRequesterResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketRequesterResponse) SetFirstName(firstName *string) {
	t.FirstName = firstName
}

func (t *TicketRequesterResponse) SetLastName(lastName *string) {
	t.LastName = lastName
}

func (t *TicketRequesterResponse) SetFullName(fullName *string) {
	t.FullName = fullName
}

func (t *TicketRequesterResponse) SetEmail(email *string) {
	t.Email = email
}

func (t *TicketRequesterResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketRequesterResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketRequesterResponse to string"
	}
	return string(jsonData)
}

func (t *TicketRequesterResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketRequesterResponse) MarshalJSON() ([]byte, error) {
	type embed TicketRequesterResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
