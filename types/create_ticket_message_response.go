package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type CreateTicketMessageResponse struct {
	TicketId        string                      `json:"ticket_id" xml:"ticket_id" required:"true"`
	Event           *TicketMessageEventResponse `json:"event" xml:"event" required:"true"`
	extraProperties map[string]interface{}
}

func (c *CreateTicketMessageResponse) GetTicketId() (value string) {
	if c == nil {
		return
	}
	return c.TicketId
}

func (c *CreateTicketMessageResponse) GetEvent() (value *TicketMessageEventResponse) {
	if c == nil {
		return
	}
	return c.Event
}

func (c *CreateTicketMessageResponse) SetTicketId(ticketId string) {
	c.TicketId = ticketId
}

func (c *CreateTicketMessageResponse) SetEvent(event *TicketMessageEventResponse) {
	c.Event = event
}

func (c *CreateTicketMessageResponse) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c CreateTicketMessageResponse) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: CreateTicketMessageResponse to string"
	}
	return string(jsonData)
}

func (c *CreateTicketMessageResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, c); err != nil {
		return err
	}
	type alias CreateTicketMessageResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*c = CreateTicketMessageResponse(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	return nil
}

func (c *CreateTicketMessageResponse) MarshalJSON() ([]byte, error) {
	type embed CreateTicketMessageResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
