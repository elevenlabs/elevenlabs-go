package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketSecondaryAssigneeChangedEventResponse struct {
	Id                string                                             `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility                              `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketSecondaryAssigneeChangedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                                                `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	Before            *TicketSecondaryAssigneeChangedEventResponseBefore `json:"before" xml:"before" required:"true"`
	After             *TicketSecondaryAssigneeChangedEventResponseAfter  `json:"after" xml:"after" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketSecondaryAssigneeChangedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketSecondaryAssigneeChangedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketSecondaryAssigneeChangedEventResponse) GetAuthor() (value *TicketSecondaryAssigneeChangedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketSecondaryAssigneeChangedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketSecondaryAssigneeChangedEventResponse) GetBefore() (value *TicketSecondaryAssigneeChangedEventResponseBefore) {
	if t == nil {
		return
	}
	return t.Before
}

func (t *TicketSecondaryAssigneeChangedEventResponse) GetAfter() (value *TicketSecondaryAssigneeChangedEventResponseAfter) {
	if t == nil {
		return
	}
	return t.After
}

func (t *TicketSecondaryAssigneeChangedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketSecondaryAssigneeChangedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketSecondaryAssigneeChangedEventResponse) SetAuthor(author *TicketSecondaryAssigneeChangedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketSecondaryAssigneeChangedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketSecondaryAssigneeChangedEventResponse) SetBefore(before *TicketSecondaryAssigneeChangedEventResponseBefore) {
	t.Before = before
}

func (t *TicketSecondaryAssigneeChangedEventResponse) SetAfter(after *TicketSecondaryAssigneeChangedEventResponseAfter) {
	t.After = after
}

func (t *TicketSecondaryAssigneeChangedEventResponse) Type() string {
	return t.type_
}

func (t *TicketSecondaryAssigneeChangedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketSecondaryAssigneeChangedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketSecondaryAssigneeChangedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketSecondaryAssigneeChangedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "secondary_assignee_changed" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "secondary_assignee_changed", *literals.Type)
	}
	t.type_ = "secondary_assignee_changed"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketSecondaryAssigneeChangedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketSecondaryAssigneeChangedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "secondary_assignee_changed",
	}
	return json.Marshal(marshaler)
}
