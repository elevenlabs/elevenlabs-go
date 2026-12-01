package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketMessageEventResponse struct {
	Id                string                            `json:"id" xml:"id" required:"true"`
	Visibility        TicketEventVisibility             `json:"visibility" xml:"visibility" required:"true"`
	Author            *TicketMessageEventResponseAuthor `json:"author" xml:"author" required:"true"`
	CreatedAtUnixSecs int                               `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	type_             string
	Body              string `json:"body" xml:"body" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketMessageEventResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketMessageEventResponse) GetVisibility() (value TicketEventVisibility) {
	if t == nil {
		return
	}
	return t.Visibility
}

func (t *TicketMessageEventResponse) GetAuthor() (value *TicketMessageEventResponseAuthor) {
	if t == nil {
		return
	}
	return t.Author
}

func (t *TicketMessageEventResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketMessageEventResponse) GetBody() (value string) {
	if t == nil {
		return
	}
	return t.Body
}

func (t *TicketMessageEventResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketMessageEventResponse) SetVisibility(visibility TicketEventVisibility) {
	t.Visibility = visibility
}

func (t *TicketMessageEventResponse) SetAuthor(author *TicketMessageEventResponseAuthor) {
	t.Author = author
}

func (t *TicketMessageEventResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketMessageEventResponse) SetBody(body string) {
	t.Body = body
}

func (t *TicketMessageEventResponse) Type() string {
	return t.type_
}

func (t *TicketMessageEventResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketMessageEventResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketMessageEventResponse to string"
	}
	return string(jsonData)
}

func (t *TicketMessageEventResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketMessageEventResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketMessageEventResponse(tmp)
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "message" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", t, "message", *literals.Type)
	}
	t.type_ = "message"
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketMessageEventResponse) MarshalJSON() ([]byte, error) {
	type embed TicketMessageEventResponse
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*t),
		Type:  "message",
	}
	return json.Marshal(marshaler)
}
