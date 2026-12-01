package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketSlaPolicyResponse struct {
	Id                string                         `json:"id" xml:"id" required:"true"`
	Name              string                         `json:"name" xml:"name" required:"true"`
	Description       *string                        `json:"description" xml:"description" required:"true"`
	Targets           []*TicketSlaPolicyTargetOutput `json:"targets" xml:"targets" required:"true"`
	Archived          bool                           `json:"archived" xml:"archived" required:"true"`
	CreatedAtUnixSecs int                            `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	UpdatedAtUnixSecs int                            `json:"updated_at_unix_secs" xml:"updated_at_unix_secs" required:"true"`
	extraProperties   map[string]interface{}
}

func (t *TicketSlaPolicyResponse) GetId() (value string) {
	if t == nil {
		return
	}
	return t.Id
}

func (t *TicketSlaPolicyResponse) GetName() (value string) {
	if t == nil {
		return
	}
	return t.Name
}

func (t *TicketSlaPolicyResponse) GetDescription() (value *string) {
	if t == nil {
		return
	}
	return t.Description
}

func (t *TicketSlaPolicyResponse) GetTargets() (value []*TicketSlaPolicyTargetOutput) {
	if t == nil {
		return
	}
	return t.Targets
}

func (t *TicketSlaPolicyResponse) GetArchived() (value bool) {
	if t == nil {
		return
	}
	return t.Archived
}

func (t *TicketSlaPolicyResponse) GetCreatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.CreatedAtUnixSecs
}

func (t *TicketSlaPolicyResponse) GetUpdatedAtUnixSecs() (value int) {
	if t == nil {
		return
	}
	return t.UpdatedAtUnixSecs
}

func (t *TicketSlaPolicyResponse) SetId(id string) {
	t.Id = id
}

func (t *TicketSlaPolicyResponse) SetName(name string) {
	t.Name = name
}

func (t *TicketSlaPolicyResponse) SetDescription(description *string) {
	t.Description = description
}

func (t *TicketSlaPolicyResponse) SetTargets(targets []*TicketSlaPolicyTargetOutput) {
	t.Targets = targets
}

func (t *TicketSlaPolicyResponse) SetArchived(archived bool) {
	t.Archived = archived
}

func (t *TicketSlaPolicyResponse) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	t.CreatedAtUnixSecs = createdAtUnixSecs
}

func (t *TicketSlaPolicyResponse) SetUpdatedAtUnixSecs(updatedAtUnixSecs int) {
	t.UpdatedAtUnixSecs = updatedAtUnixSecs
}

func (t *TicketSlaPolicyResponse) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketSlaPolicyResponse) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketSlaPolicyResponse to string"
	}
	return string(jsonData)
}

func (t *TicketSlaPolicyResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketSlaPolicyResponse) MarshalJSON() ([]byte, error) {
	type embed TicketSlaPolicyResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
