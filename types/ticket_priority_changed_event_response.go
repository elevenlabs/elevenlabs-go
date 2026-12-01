package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketPriorityChangedEventResponse struct {
	Id                string                                    `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility                     `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketPriorityChangedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                                       `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	Before            *TicketPriority `json:"before" xml:"before" required:"true"`
	After             *TicketPriority `json:"after" xml:"after" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketPriorityChangedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketPriorityChangedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketPriorityChangedEventResponse) GetAuthor() (value *TicketPriorityChangedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketPriorityChangedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketPriorityChangedEventResponse) GetBefore() (value *TicketPriority) {
	if t == nil {
		return
	}
	return t.Before
}

func (t *TicketPriorityChangedEventResponse) GetAfter() (value *TicketPriority) {
	if t == nil {
		return
	}
	return t.After
}

func (t *TicketPriorityChangedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketPriorityChangedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketPriorityChangedEventResponse) SetAuthor(author *TicketPriorityChangedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketPriorityChangedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketPriorityChangedEventResponse) SetBefore(before *TicketPriority) {
	t.Before = before
}

func (t *TicketPriorityChangedEventResponse) SetAfter(after *TicketPriority) {
	t.After = after
}

func (t *TicketPriorityChangedEventResponse) Type() string {
	return t.type_
}

func (t *TicketPriorityChangedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketPriorityChangedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketPriorityChangedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketPriorityChangedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "priority_changed" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "priority_changed", *literals.Type)
	}
	t.type_ = "priority_changed"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketPriorityChangedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketPriorityChangedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "priority_changed",
	}
	return json.Marshal(marshaler)
}
