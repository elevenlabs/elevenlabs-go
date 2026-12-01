package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketCreatedEventResponse struct {
	Id                string                            `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility             `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketCreatedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                               `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	Priority          *TicketPriority `json:"priority" xml:"priority" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketCreatedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketCreatedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketCreatedEventResponse) GetAuthor() (value *TicketCreatedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketCreatedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketCreatedEventResponse) GetPriority() (value *TicketPriority) {
	if t == nil {
		return
	}
	return t.Priority
}

func (t *TicketCreatedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketCreatedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketCreatedEventResponse) SetAuthor(author *TicketCreatedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketCreatedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketCreatedEventResponse) SetPriority(priority *TicketPriority) {
	t.Priority = priority
}

func (t *TicketCreatedEventResponse) Type() string {
	return t.type_
}

func (t *TicketCreatedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketCreatedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketCreatedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketCreatedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "ticket_created" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "ticket_created", *literals.Type)
	}
	t.type_ = "ticket_created"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketCreatedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketCreatedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "ticket_created",
	}
	return json.Marshal(marshaler)
}
