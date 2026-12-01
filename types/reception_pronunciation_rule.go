package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// How the receptionist should say one word (or phrase) on calls.
//
// The rule rewrites only what the receptionist *says* — transcripts, messages
// and everything written keep the original spelling.
type ReceptionPronunciationRule struct {
	Word            StrippedStr `json:"word" xml:"word" required:"true"`
	Pronunciation   StrippedStr `json:"pronunciation" xml:"pronunciation" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionPronunciationRule) GetWord() (value StrippedStr) {
	if r == nil {
		return
	}
	return r.Word
}

func (r *ReceptionPronunciationRule) GetPronunciation() (value StrippedStr) {
	if r == nil {
		return
	}
	return r.Pronunciation
}

func (r *ReceptionPronunciationRule) SetWord(word StrippedStr) {
	r.Word = word
}

func (r *ReceptionPronunciationRule) SetPronunciation(pronunciation StrippedStr) {
	r.Pronunciation = pronunciation
}

func (r *ReceptionPronunciationRule) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionPronunciationRule) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionPronunciationRule to string"
	}
	return string(jsonData)
}

func (r *ReceptionPronunciationRule) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ReceptionPronunciationRule
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ReceptionPronunciationRule(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ReceptionPronunciationRule) MarshalJSON() ([]byte, error) {
	type embed ReceptionPronunciationRule
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
