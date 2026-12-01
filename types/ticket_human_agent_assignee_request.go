package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketHumanAgentAssigneeRequest struct {
	Id              string `json:"id" xml:"id" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TicketHumanAgentAssigneeRequest) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketHumanAgentAssigneeRequest) SetId(id string) {
	t.Id = id
}

func (t *TicketHumanAgentAssigneeRequest) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketHumanAgentAssigneeRequest) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketHumanAgentAssigneeRequest to string"
	}
	return string(jsonData)
}

func (t *TicketHumanAgentAssigneeRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketHumanAgentAssigneeRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketHumanAgentAssigneeRequest(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketHumanAgentAssigneeRequest) MarshalJSON() ([]byte, error) {
	type embed TicketHumanAgentAssigneeRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
