package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type KeytermsUpdated struct {
	MessageType *string `json:"message_type,omitempty" xml:"message_type,omitempty"`
	// Zero-based audio channel index, present on multichannel sessions.
	ChannelIndex    *int `json:"channel_index,omitempty" xml:"channel_index,omitempty"`
	KeytermCount    int  `json:"keyterm_count" xml:"keyterm_count" required:"true"`
	extraProperties map[string]interface{}
}

func (k *KeytermsUpdated) GetMessageType() (value *string) {
	if k == nil {
		return
	}
	return k.MessageType
}

func (k *KeytermsUpdated) GetChannelIndex() (value *int) {
	if k == nil {
		return
	}
	return k.ChannelIndex
}

func (k *KeytermsUpdated) GetKeytermCount() (value int) {
	if k == nil {
		return
	}
	return k.KeytermCount
}

func (k *KeytermsUpdated) SetMessageType(messageType *string) {
	k.MessageType = messageType
}

func (k *KeytermsUpdated) SetChannelIndex(channelIndex *int) {
	k.ChannelIndex = channelIndex
}

func (k *KeytermsUpdated) SetKeytermCount(keytermCount int) {
	k.KeytermCount = keytermCount
}

func (k *KeytermsUpdated) GetExtraProperties() map[string]interface{} {
	if k == nil {
		return nil
	}
	return k.extraProperties
}

func (k KeytermsUpdated) String() string {
	jsonData, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return "error converting struct: KeytermsUpdated to string"
	}
	return string(jsonData)
}

func (k *KeytermsUpdated) UnmarshalJSON(data []byte) error {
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

func (k *KeytermsUpdated) MarshalJSON() ([]byte, error) {
	type embed KeytermsUpdated
	var marshaler = struct {
		embed
	}{
		embed: embed(*k),
	}
	return json.Marshal(marshaler)
}
