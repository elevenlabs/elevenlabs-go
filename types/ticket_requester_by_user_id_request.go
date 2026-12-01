package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketRequesterByUserIdRequest struct {
	Value           string `json:"value" xml:"value" required:"true" minLength:"1"`
	extraProperties map[string]interface{}
}

func (t *TicketRequesterByUserIdRequest) GetValue() (value string) {
	if t == nil {
		return
	}
	return t.Value
}

func (t *TicketRequesterByUserIdRequest) SetValue(value string) {
	t.Value = value
}

func (t *TicketRequesterByUserIdRequest) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketRequesterByUserIdRequest) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketRequesterByUserIdRequest to string"
	}
	return string(jsonData)
}

func (t *TicketRequesterByUserIdRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, t); err != nil {
		return err
	}
	type alias TicketRequesterByUserIdRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*t = TicketRequesterByUserIdRequest(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketRequesterByUserIdRequest) MarshalJSON() ([]byte, error) {
	type embed TicketRequesterByUserIdRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
