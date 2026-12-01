package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketDeadlineChangedEventResponse struct {
	Id                string                                    `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility                     `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketDeadlineChangedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                                       `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	Before            *int `json:"before" xml:"before" required:"true"`
	After             *int `json:"after" xml:"after" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketDeadlineChangedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketDeadlineChangedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketDeadlineChangedEventResponse) GetAuthor() (value *TicketDeadlineChangedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketDeadlineChangedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketDeadlineChangedEventResponse) GetBefore() (value *int) {
	if t == nil {
		return
	}
	return t.Before
}

func (t *TicketDeadlineChangedEventResponse) GetAfter() (value *int) {
	if t == nil {
		return
	}
	return t.After
}

func (t *TicketDeadlineChangedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketDeadlineChangedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketDeadlineChangedEventResponse) SetAuthor(author *TicketDeadlineChangedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketDeadlineChangedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketDeadlineChangedEventResponse) SetBefore(before *int) {
	t.Before = before
}

func (t *TicketDeadlineChangedEventResponse) SetAfter(after *int) {
	t.After = after
}

func (t *TicketDeadlineChangedEventResponse) Type() string {
	return t.type_
}

func (t *TicketDeadlineChangedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketDeadlineChangedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketDeadlineChangedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketDeadlineChangedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "deadline_changed" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "deadline_changed", *literals.Type)
	}
	t.type_ = "deadline_changed"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketDeadlineChangedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketDeadlineChangedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "deadline_changed",
	}
	return json.Marshal(marshaler)
}
