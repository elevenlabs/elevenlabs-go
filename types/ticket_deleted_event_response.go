package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketDeletedEventResponse struct {
	Id                string                            `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility             `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketDeletedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                               `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	extraProperties   map[string]interface{}
}

func (t *TicketDeletedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketDeletedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketDeletedEventResponse) GetAuthor() (value *TicketDeletedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketDeletedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketDeletedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketDeletedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketDeletedEventResponse) SetAuthor(author *TicketDeletedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketDeletedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketDeletedEventResponse) Type() string {
	return t.type_
}

func (t *TicketDeletedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketDeletedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketDeletedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketDeletedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketDeletedEventResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketDeletedEventResponse(tmp)
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "ticket_deleted" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "ticket_deleted", *literals.Type)
	}
	t.type_ = "ticket_deleted"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketDeletedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketDeletedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "ticket_deleted",
	}
	return json.Marshal(marshaler)
}
