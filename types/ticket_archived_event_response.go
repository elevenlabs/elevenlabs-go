package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketArchivedEventResponse struct {
	Id                string                             `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility              `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketArchivedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                                `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	extraProperties   map[string]interface{}
}

func (t *TicketArchivedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketArchivedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketArchivedEventResponse) GetAuthor() (value *TicketArchivedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketArchivedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketArchivedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketArchivedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketArchivedEventResponse) SetAuthor(author *TicketArchivedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketArchivedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketArchivedEventResponse) Type() string {
	return t.type_
}

func (t *TicketArchivedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketArchivedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketArchivedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketArchivedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketArchivedEventResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketArchivedEventResponse(tmp)
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "ticket_archived" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "ticket_archived", *literals.Type)
	}
	t.type_ = "ticket_archived"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketArchivedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketArchivedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "ticket_archived",
	}
	return json.Marshal(marshaler)
}
