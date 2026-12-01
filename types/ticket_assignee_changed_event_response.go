package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketAssigneeChangedEventResponse struct {
	Id                string                                    `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility                     `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketAssigneeChangedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                                       `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	Before            *TicketAssigneeChangedEventResponseBefore `json:"before" xml:"before" required:"true"`
	After             *TicketAssigneeChangedEventResponseAfter  `json:"after" xml:"after" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketAssigneeChangedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketAssigneeChangedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketAssigneeChangedEventResponse) GetAuthor() (value *TicketAssigneeChangedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketAssigneeChangedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketAssigneeChangedEventResponse) GetBefore() (value *TicketAssigneeChangedEventResponseBefore) {
	if t == nil {
		return
	}
	return t.Before
}

func (t *TicketAssigneeChangedEventResponse) GetAfter() (value *TicketAssigneeChangedEventResponseAfter) {
	if t == nil {
		return
	}
	return t.After
}

func (t *TicketAssigneeChangedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketAssigneeChangedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketAssigneeChangedEventResponse) SetAuthor(author *TicketAssigneeChangedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketAssigneeChangedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketAssigneeChangedEventResponse) SetBefore(before *TicketAssigneeChangedEventResponseBefore) {
	t.Before = before
}

func (t *TicketAssigneeChangedEventResponse) SetAfter(after *TicketAssigneeChangedEventResponseAfter) {
	t.After = after
}

func (t *TicketAssigneeChangedEventResponse) Type() string {
	return t.type_
}

func (t *TicketAssigneeChangedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketAssigneeChangedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketAssigneeChangedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketAssigneeChangedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "assignee_changed" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "assignee_changed", *literals.Type)
	}
	t.type_ = "assignee_changed"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketAssigneeChangedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketAssigneeChangedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "assignee_changed",
	}
	return json.Marshal(marshaler)
}
