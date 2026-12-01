package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketTagResponse struct {
	Id              string `json:"id" xml:"id" required:"true"`
	Name            string `json:"name" xml:"name" required:"true"`
	Archived        bool   `json:"archived" xml:"archived" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TicketTagResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketTagResponse) GetName() (value string) {
	if t == nil {
		return
	}
	return t.Name
}

func (t *TicketTagResponse) GetArchived() (value bool) {
	if t == nil {
		return
	}
	return t.Archived
}

func (t *TicketTagResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketTagResponse) SetName(name string) {
	t.Name = name
}

func (t *TicketTagResponse) SetArchived(archived bool) {
	t.Archived = archived
}

func (t *TicketTagResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketTagResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketTagResponse to string"
	}
	return string(jsonData)
}

func (t *TicketTagResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketTagResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketTagResponse(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketTagResponse) MarshalJSON() ([]byte, error) {
	type embed TicketTagResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
