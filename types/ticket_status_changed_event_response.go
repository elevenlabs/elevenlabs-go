package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketStatusChangedEventResponse struct {
	Id                string                                  `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility                   `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketStatusChangedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                                     `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	Before            TicketStatus `json:"before" xml:"before" required:"true"`
	After             TicketStatus `json:"after" xml:"after" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketStatusChangedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketStatusChangedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketStatusChangedEventResponse) GetAuthor() (value *TicketStatusChangedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketStatusChangedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketStatusChangedEventResponse) GetBefore() (value TicketStatus) {
	if t == nil {
		return
	}
	return t.Before
}

func (t *TicketStatusChangedEventResponse) GetAfter() (value TicketStatus) {
	if t == nil {
		return
	}
	return t.After
}

func (t *TicketStatusChangedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketStatusChangedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketStatusChangedEventResponse) SetAuthor(author *TicketStatusChangedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketStatusChangedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketStatusChangedEventResponse) SetBefore(before TicketStatus) {
	t.Before = before
}

func (t *TicketStatusChangedEventResponse) SetAfter(after TicketStatus) {
	t.After = after
}

func (t *TicketStatusChangedEventResponse) Type() string {
	return t.type_
}

func (t *TicketStatusChangedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketStatusChangedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketStatusChangedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketStatusChangedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketStatusChangedEventResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketStatusChangedEventResponse(tmp)
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "status_changed" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "status_changed", *literals.Type)
	}
	t.type_ = "status_changed"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketStatusChangedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketStatusChangedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "status_changed",
	}
	return json.Marshal(marshaler)
}
