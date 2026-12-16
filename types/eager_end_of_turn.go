package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type EagerEndOfTurn struct {
	MessageType *string `json:"message_type,omitempty" xml:"message_type,omitempty"`
	// Zero-based audio channel index, present on multichannel sessions.
	ChannelIndex    *int    `json:"channel_index,omitempty" xml:"channel_index,omitempty"`
	Text            string  `json:"text" xml:"text" required:"true"`
	TurnProbability float64 `json:"turn_probability" xml:"turn_probability" required:"true"`
	extraProperties map[string]interface{}
}

func (e *EagerEndOfTurn) GetMessageType() (value *string) {
	if e == nil {
		return
	}
	return e.MessageType
}

func (e *EagerEndOfTurn) GetChannelIndex() (value *int) {
	if e == nil {
		return
	}
	return e.ChannelIndex
}

func (e *EagerEndOfTurn) GetText() (value string) {
	if e == nil {
		return
	}
	return e.Text
}

func (e *EagerEndOfTurn) GetTurnProbability() (value float64) {
	if e == nil {
		return
	}
	return e.TurnProbability
}

func (e *EagerEndOfTurn) SetMessageType(messageType *string) {
	e.MessageType = messageType
}

func (e *EagerEndOfTurn) SetChannelIndex(channelIndex *int) {
	e.ChannelIndex = channelIndex
}

func (e *EagerEndOfTurn) SetText(text string) {
	e.Text = text
}

func (e *EagerEndOfTurn) SetTurnProbability(turnProbability float64) {
	e.TurnProbability = turnProbability
}

func (e *EagerEndOfTurn) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e EagerEndOfTurn) String() string {
	jsonData, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return "error converting struct: EagerEndOfTurn to string"
	}
	return string(jsonData)
}

func (e *EagerEndOfTurn) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, e); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	return nil
}

func (e *EagerEndOfTurn) MarshalJSON() ([]byte, error) {
	type embed EagerEndOfTurn
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	return json.Marshal(marshaler)
}
