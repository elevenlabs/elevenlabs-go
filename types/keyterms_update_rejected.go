package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type KeytermsUpdateRejected struct {
	MessageType *string `json:"message_type,omitempty" xml:"message_type,omitempty"`
	// Zero-based audio channel index, present on multichannel sessions.
	ChannelIndex    *int                         `json:"channel_index,omitempty" xml:"channel_index,omitempty"`
	Reason          KeytermsUpdateRejectedReason `json:"reason" xml:"reason" required:"true"`
	Detail          string                       `json:"detail" xml:"detail" required:"true"`
	extraProperties map[string]interface{}
}

func (k *KeytermsUpdateRejected) GetMessageType() (value *string) {
	if k == nil {
		return
	}
	return k.MessageType
}

func (k *KeytermsUpdateRejected) GetChannelIndex() (value *int) {
	if k == nil {
		return
	}
	return k.ChannelIndex
}

func (k *KeytermsUpdateRejected) GetReason() (value KeytermsUpdateRejectedReason) {
	if k == nil {
		return
	}
	return k.Reason
}

func (k *KeytermsUpdateRejected) GetDetail() (value string) {
	if k == nil {
		return
	}
	return k.Detail
}

func (k *KeytermsUpdateRejected) SetMessageType(messageType *string) {
	k.MessageType = messageType
}

func (k *KeytermsUpdateRejected) SetChannelIndex(channelIndex *int) {
	k.ChannelIndex = channelIndex
}

func (k *KeytermsUpdateRejected) SetReason(reason KeytermsUpdateRejectedReason) {
	k.Reason = reason
}

func (k *KeytermsUpdateRejected) SetDetail(detail string) {
	k.Detail = detail
}

func (k *KeytermsUpdateRejected) GetExtraProperties() map[string]interface{} {
	if k == nil {
		return nil
	}
	return k.extraProperties
}

func (k KeytermsUpdateRejected) String() string {
	jsonData, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return "error converting struct: KeytermsUpdateRejected to string"
	}
	return string(jsonData)
}

func (k *KeytermsUpdateRejected) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, k); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *k)
	if err != nil {
		return err
	}
	k.extraProperties = extraProperties
	return nil
}

func (k *KeytermsUpdateRejected) MarshalJSON() ([]byte, error) {
	type embed KeytermsUpdateRejected
	var marshaler = struct {
		embed
	}{
		embed: embed(*k),
	}
	return json.Marshal(marshaler)
}
