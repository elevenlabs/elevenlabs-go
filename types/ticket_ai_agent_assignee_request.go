package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketAiAgentAssigneeRequest struct {
	Id              string `json:"id" xml:"id" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TicketAiAgentAssigneeRequest) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketAiAgentAssigneeRequest) SetId(id string) {
	t.Id = id
}

func (t *TicketAiAgentAssigneeRequest) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketAiAgentAssigneeRequest) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketAiAgentAssigneeRequest to string"
	}
	return string(jsonData)
}

func (t *TicketAiAgentAssigneeRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketAiAgentAssigneeRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketAiAgentAssigneeRequest(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketAiAgentAssigneeRequest) MarshalJSON() ([]byte, error) {
	type embed TicketAiAgentAssigneeRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
