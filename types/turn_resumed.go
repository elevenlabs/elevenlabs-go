package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TurnResumed struct {
	MessageType *string `json:"message_type,omitempty" xml:"message_type,omitempty"`
	// Zero-based audio channel index, present on multichannel sessions.
	ChannelIndex    *int   `json:"channel_index,omitempty" xml:"channel_index,omitempty"`
	Text            string `json:"text" xml:"text" required:"true"`
	extraProperties map[string]interface{}
}

func (t *TurnResumed) GetMessageType() (value *string) {
	if t == nil {
		return
	}
	return t.MessageType
}

func (t *TurnResumed) GetChannelIndex() (value *int) {
	if t == nil {
		return
	}
	return t.ChannelIndex
}

func (t *TurnResumed) GetText() (value string) {
	if t == nil {
		return
	}
	return t.Text
}

func (t *TurnResumed) SetMessageType(messageType *string) {
	t.MessageType = messageType
}

func (t *TurnResumed) SetChannelIndex(channelIndex *int) {
	t.ChannelIndex = channelIndex
}

func (t *TurnResumed) SetText(text string) {
	t.Text = text
}

func (t *TurnResumed) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TurnResumed) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TurnResumed to string"
	}
	return string(jsonData)
}

func (t *TurnResumed) UnmarshalJSON(data []byte) error {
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

func (t *TurnResumed) MarshalJSON() ([]byte, error) {
	type embed TurnResumed
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
