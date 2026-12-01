package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketRequesterByEmailRequest struct {
	Value           string  `json:"value" xml:"value" required:"true" minLength:"1"`
	FullName        *string `json:"full_name,omitempty" xml:"full_name,omitempty" minLength:"1"`
	extraProperties map[string]interface{}
}

func (t *TicketRequesterByEmailRequest) GetValue() (value string) {
	if t == nil {
		return
	}
	return t.Value
}

func (t *TicketRequesterByEmailRequest) GetFullName() (value *string) {
	if t == nil {
		return
	}
	return t.FullName
}

func (t *TicketRequesterByEmailRequest) SetValue(value string) {
	t.Value = value
}

func (t *TicketRequesterByEmailRequest) SetFullName(fullName *string) {
	t.FullName = fullName
}

func (t *TicketRequesterByEmailRequest) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketRequesterByEmailRequest) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketRequesterByEmailRequest to string"
	}
	return string(jsonData)
}

func (t *TicketRequesterByEmailRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketRequesterByEmailRequest) MarshalJSON() ([]byte, error) {
	type embed TicketRequesterByEmailRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
