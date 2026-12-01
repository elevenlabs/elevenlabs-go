package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketTagIdsChangedEventResponse struct {
	Id                string                                  `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility                   `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketTagIdsChangedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                                     `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	Before            []string `json:"before" xml:"before" required:"true"`
	After             []string `json:"after" xml:"after" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketTagIdsChangedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketTagIdsChangedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketTagIdsChangedEventResponse) GetAuthor() (value *TicketTagIdsChangedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketTagIdsChangedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketTagIdsChangedEventResponse) GetBefore() (value []string) {
	if t == nil {
		return
	}
	return t.Before
}

func (t *TicketTagIdsChangedEventResponse) GetAfter() (value []string) {
	if t == nil {
		return
	}
	return t.After
}

func (t *TicketTagIdsChangedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketTagIdsChangedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketTagIdsChangedEventResponse) SetAuthor(author *TicketTagIdsChangedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketTagIdsChangedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketTagIdsChangedEventResponse) SetBefore(before []string) {
	t.Before = before
}

func (t *TicketTagIdsChangedEventResponse) SetAfter(after []string) {
	t.After = after
}

func (t *TicketTagIdsChangedEventResponse) Type() string {
	return t.type_
}

func (t *TicketTagIdsChangedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketTagIdsChangedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketTagIdsChangedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketTagIdsChangedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketTagIdsChangedEventResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketTagIdsChangedEventResponse(tmp)
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "tag_ids_changed" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "tag_ids_changed", *literals.Type)
	}
	t.type_ = "tag_ids_changed"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketTagIdsChangedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketTagIdsChangedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "tag_ids_changed",
	}
	return json.Marshal(marshaler)
}
