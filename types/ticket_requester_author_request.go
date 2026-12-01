package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type TicketRequesterAuthorRequest struct {
	extraProperties map[string]interface{}
}

func (t *TicketRequesterAuthorRequest) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketRequesterAuthorRequest) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketRequesterAuthorRequest to string"
	}
	return string(jsonData)
}

func (t *TicketRequesterAuthorRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler TicketRequesterAuthorRequest
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TicketRequesterAuthorRequest(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketRequesterAuthorRequest) MarshalJSON() ([]byte, error) {
	type embed TicketRequesterAuthorRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
