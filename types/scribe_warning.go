package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ScribeWarning struct {
	MessageType *string `json:"message_type,omitempty" xml:"message_type,omitempty"`
	// Zero-based audio channel index, present on multichannel sessions.
	ChannelIndex    *int   `json:"channel_index,omitempty" xml:"channel_index,omitempty"`
	Warning         string `json:"warning" xml:"warning" required:"true"`
	extraProperties map[string]interface{}
}

func (s *ScribeWarning) GetMessageType() (value *string) {
	if s == nil {
		return
	}
	return s.MessageType
}

func (s *ScribeWarning) GetChannelIndex() (value *int) {
	if s == nil {
		return
	}
	return s.ChannelIndex
}

func (s *ScribeWarning) GetWarning() (value string) {
	if s == nil {
		return
	}
	return s.Warning
}

func (s *ScribeWarning) SetMessageType(messageType *string) {
	s.MessageType = messageType
}

func (s *ScribeWarning) SetChannelIndex(channelIndex *int) {
	s.ChannelIndex = channelIndex
}

func (s *ScribeWarning) SetWarning(warning string) {
	s.Warning = warning
}

func (s *ScribeWarning) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s ScribeWarning) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: ScribeWarning to string"
	}
	return string(jsonData)
}

func (s *ScribeWarning) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, s); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	return nil
}

func (s *ScribeWarning) MarshalJSON() ([]byte, error) {
	type embed ScribeWarning
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	return json.Marshal(marshaler)
}
