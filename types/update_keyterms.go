package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type UpdateKeyterms struct {
	MessageType     *string  `json:"message_type,omitempty" xml:"message_type,omitempty"`
	Keyterms        []string `json:"keyterms" xml:"keyterms" required:"true"`
	extraProperties map[string]interface{}
}

func (u *UpdateKeyterms) GetMessageType() (value *string) {
	if u == nil {
		return
	}
	return u.MessageType
}

func (u *UpdateKeyterms) GetKeyterms() (value []string) {
	if u == nil {
		return
	}
	return u.Keyterms
}

func (u *UpdateKeyterms) SetMessageType(messageType *string) {
	u.MessageType = messageType
}

func (u *UpdateKeyterms) SetKeyterms(keyterms []string) {
	u.Keyterms = keyterms
}

func (u *UpdateKeyterms) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u UpdateKeyterms) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateKeyterms to string"
	}
	return string(jsonData)
}

func (u *UpdateKeyterms) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateKeyterms
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateKeyterms(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	return nil
}

func (u *UpdateKeyterms) MarshalJSON() ([]byte, error) {
	type embed UpdateKeyterms
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	return json.Marshal(marshaler)
}
