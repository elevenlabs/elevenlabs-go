package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionConversationCallerMessage struct {
	MessageId     string `json:"message_id" xml:"message_id" required:"true"`
	Body          string `json:"body" xml:"body" required:"true"`
	FromName      string `json:"from_name" xml:"from_name" required:"true"`
	FromPhone     string `json:"from_phone" xml:"from_phone" required:"true"`
	PhoneVerified bool   `json:"phone_verified" xml:"phone_verified" required:"true"`
	// What kind of message this is, e.g. Job request.
	Label           string         `json:"label" xml:"label" required:"true"`
	Priority        PriorityIntent `json:"priority" xml:"priority" required:"true"`
	CreatedAtUnix   int            `json:"created_at_unix" xml:"created_at_unix" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionConversationCallerMessage) GetMessageId() (value string) {
	if r == nil {
		return
	}
	return r.MessageId
}

func (r *ReceptionConversationCallerMessage) GetBody() (value string) {
	if r == nil {
		return
	}
	return r.Body
}

func (r *ReceptionConversationCallerMessage) GetFromName() (value string) {
	if r == nil {
		return
	}
	return r.FromName
}

func (r *ReceptionConversationCallerMessage) GetFromPhone() (value string) {
	if r == nil {
		return
	}
	return r.FromPhone
}

func (r *ReceptionConversationCallerMessage) GetPhoneVerified() (value bool) {
	if r == nil {
		return
	}
	return r.PhoneVerified
}

func (r *ReceptionConversationCallerMessage) GetLabel() (value string) {
	if r == nil {
		return
	}
	return r.Label
}

func (r *ReceptionConversationCallerMessage) GetPriority() (value PriorityIntent) {
	if r == nil {
		return
	}
	return r.Priority
}

func (r *ReceptionConversationCallerMessage) GetCreatedAtUnix() (value int) {
	if r == nil {
		return
	}
	return r.CreatedAtUnix
}

func (r *ReceptionConversationCallerMessage) SetMessageId(messageId string) {
	r.MessageId = messageId
}

func (r *ReceptionConversationCallerMessage) SetBody(body string) {
	r.Body = body
}

func (r *ReceptionConversationCallerMessage) SetFromName(fromName string) {
	r.FromName = fromName
}

func (r *ReceptionConversationCallerMessage) SetFromPhone(fromPhone string) {
	r.FromPhone = fromPhone
}

func (r *ReceptionConversationCallerMessage) SetPhoneVerified(phoneVerified bool) {
	r.PhoneVerified = phoneVerified
}

func (r *ReceptionConversationCallerMessage) SetLabel(label string) {
	r.Label = label
}

func (r *ReceptionConversationCallerMessage) SetPriority(priority PriorityIntent) {
	r.Priority = priority
}

func (r *ReceptionConversationCallerMessage) SetCreatedAtUnix(createdAtUnix int) {
	r.CreatedAtUnix = createdAtUnix
}

func (r *ReceptionConversationCallerMessage) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionConversationCallerMessage) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionConversationCallerMessage to string"
	}
	return string(jsonData)
}

func (r *ReceptionConversationCallerMessage) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ReceptionConversationCallerMessage
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ReceptionConversationCallerMessage(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ReceptionConversationCallerMessage) MarshalJSON() ([]byte, error) {
	type embed ReceptionConversationCallerMessage
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
