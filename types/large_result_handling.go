package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type LargeResultHandling struct {
	Enabled bool `json:"enabled" xml:"enabled" required:"true"`
	// Results longer than this many characters reach the agent in text conversations as a preview it can read from; if not set, the default for the model is used.
	MaxTextResultLength *int `json:"max_text_result_length,omitempty" xml:"max_text_result_length,omitempty" max:"262144"`
	// Results longer than this many characters reach the agent in voice conversations as a preview it can read from; if not set, the default for the model is used.
	MaxVoiceResultLength *int `json:"max_voice_result_length,omitempty" xml:"max_voice_result_length,omitempty" max:"262144"`
	extraProperties      map[string]interface{}
}

func (l *LargeResultHandling) GetEnabled() (value bool) {
	if l == nil {
		return
	}
	return l.Enabled
}

func (l *LargeResultHandling) GetMaxTextResultLength() (value *int) {
	if l == nil {
		return
	}
	return l.MaxTextResultLength
}

func (l *LargeResultHandling) GetMaxVoiceResultLength() (value *int) {
	if l == nil {
		return
	}
	return l.MaxVoiceResultLength
}

func (l *LargeResultHandling) SetEnabled(enabled bool) {
	l.Enabled = enabled
}

func (l *LargeResultHandling) SetMaxTextResultLength(maxTextResultLength *int) {
	l.MaxTextResultLength = maxTextResultLength
}

func (l *LargeResultHandling) SetMaxVoiceResultLength(maxVoiceResultLength *int) {
	l.MaxVoiceResultLength = maxVoiceResultLength
}

func (l *LargeResultHandling) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l LargeResultHandling) String() string {
	jsonData, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return "error converting struct: LargeResultHandling to string"
	}
	return string(jsonData)
}

func (l *LargeResultHandling) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, l); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	return nil
}

func (l *LargeResultHandling) MarshalJSON() ([]byte, error) {
	type embed LargeResultHandling
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	return json.Marshal(marshaler)
}
