package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type TicketHumanAgentAuthorRequest struct {
	extraProperties map[string]interface{}
}

func (t *TicketHumanAgentAuthorRequest) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketHumanAgentAuthorRequest) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketHumanAgentAuthorRequest to string"
	}
	return string(jsonData)
}

func (t *TicketHumanAgentAuthorRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler TicketHumanAgentAuthorRequest
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TicketHumanAgentAuthorRequest(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketHumanAgentAuthorRequest) MarshalJSON() ([]byte, error) {
	type embed TicketHumanAgentAuthorRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
