package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketSubscriberRequest struct {
	Type            *string `json:"type,omitempty" xml:"type,omitempty"`
	Id              string  `json:"id" xml:"id" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TicketSubscriberRequest) GetType() (value *string) {
	if t == nil {
		return
	}
	return t.Type
}

func (t *TicketSubscriberRequest) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketSubscriberRequest) SetType(type_ *string) {
	t.Type = type_
}

func (t *TicketSubscriberRequest) SetId(id string) {
	t.Id = id
}

func (t *TicketSubscriberRequest) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketSubscriberRequest) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketSubscriberRequest to string"
	}
	return string(jsonData)
}

func (t *TicketSubscriberRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketSubscriberRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketSubscriberRequest(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketSubscriberRequest) MarshalJSON() ([]byte, error) {
	type embed TicketSubscriberRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
