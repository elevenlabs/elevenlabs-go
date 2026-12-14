package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type UpdateKeyterms struct {
	messageType     string
	Keyterms        []string `json:"keyterms" xml:"keyterms" required:"true"`
	extraProperties map[string]interface{}
}

func (u *UpdateKeyterms) GetKeyterms() (value []string) {
	if u == nil {
		return
	}
	return u.Keyterms
}

func (u *UpdateKeyterms) SetKeyterms(keyterms []string) {
	u.Keyterms = keyterms
}

func (u *UpdateKeyterms) MessageType() string {
	return u.messageType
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
	if err := unmarshal.ValidateRequiredJSONKeys(data, u); err != nil {
		return err
	}
	type alias UpdateKeyterms
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*u = UpdateKeyterms(tmp)
	var literals struct {
		MessageType *string `json:"message_type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.MessageType != nil && *literals.MessageType != "update_keyterms" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", u, "update_keyterms", *literals.MessageType)
	}
	u.messageType = "update_keyterms"
	extraProperties, err := internal.ExtractExtraProperties(data, *u, "message_type")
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
		MessageType string `json:"message_type"`
	}{
		embed:       embed(*u),
		MessageType: "update_keyterms",
	}
	return json.Marshal(marshaler)
}
