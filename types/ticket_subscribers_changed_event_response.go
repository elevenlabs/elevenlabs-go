package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketSubscribersChangedEventResponse struct {
	Id                string                                       `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility                        `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketSubscribersChangedEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                                          `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	Before            []*TicketSubscriberResponse `json:"before" xml:"before" required:"true"`
	After             []*TicketSubscriberResponse `json:"after" xml:"after" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketSubscribersChangedEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketSubscribersChangedEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketSubscribersChangedEventResponse) GetAuthor() (value *TicketSubscribersChangedEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketSubscribersChangedEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketSubscribersChangedEventResponse) GetBefore() (value []*TicketSubscriberResponse) {
	if t == nil {
		return
	}
	return t.Before
}

func (t *TicketSubscribersChangedEventResponse) GetAfter() (value []*TicketSubscriberResponse) {
	if t == nil {
		return
	}
	return t.After
}

func (t *TicketSubscribersChangedEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketSubscribersChangedEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketSubscribersChangedEventResponse) SetAuthor(author *TicketSubscribersChangedEventResponseAuthor) {
	t.Author = author
}

func (t *TicketSubscribersChangedEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketSubscribersChangedEventResponse) SetBefore(before []*TicketSubscriberResponse) {
	t.Before = before
}

func (t *TicketSubscribersChangedEventResponse) SetAfter(after []*TicketSubscriberResponse) {
	t.After = after
}

func (t *TicketSubscribersChangedEventResponse) Type() string {
	return t.type_
}

func (t *TicketSubscribersChangedEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketSubscribersChangedEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketSubscribersChangedEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketSubscribersChangedEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketSubscribersChangedEventResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketSubscribersChangedEventResponse(tmp)
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "subscribers_changed" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "subscribers_changed", *literals.Type)
	}
	t.type_ = "subscribers_changed"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketSubscribersChangedEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketSubscribersChangedEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "subscribers_changed",
	}
	return json.Marshal(marshaler)
}
