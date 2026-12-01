package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketSubjectChangedEventResponse struct {
	Id                string                                   `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility                    `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketSubjectChangedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                                      `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	Before            string `json:"before" xml:"before" required:"true"`
	After             string `json:"after" xml:"after" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketSubjectChangedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketSubjectChangedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketSubjectChangedEventResponse) GetAuthor() (value *TicketSubjectChangedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketSubjectChangedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketSubjectChangedEventResponse) GetBefore() (value string) {
	if t == nil {
		return
	}
	return t.Before
}

func (t *TicketSubjectChangedEventResponse) GetAfter() (value string) {
	if t == nil {
		return
	}
	return t.After
}

func (t *TicketSubjectChangedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketSubjectChangedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketSubjectChangedEventResponse) SetAuthor(author *TicketSubjectChangedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketSubjectChangedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketSubjectChangedEventResponse) SetBefore(before string) {
	t.Before = before
}

func (t *TicketSubjectChangedEventResponse) SetAfter(after string) {
	t.After = after
}

func (t *TicketSubjectChangedEventResponse) Type() string {
	return t.type_
}

func (t *TicketSubjectChangedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketSubjectChangedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketSubjectChangedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketSubjectChangedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketSubjectChangedEventResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketSubjectChangedEventResponse(tmp)
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "subject_changed" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "subject_changed", *literals.Type)
	}
	t.type_ = "subject_changed"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketSubjectChangedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketSubjectChangedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "subject_changed",
	}
	return json.Marshal(marshaler)
}
