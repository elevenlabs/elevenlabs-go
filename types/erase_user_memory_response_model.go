package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type EraseUserMemoryResponseModel struct {
	// The agent remembers nothing about the user from before this time.
	ErasedAtUnixSecs int `json:"erased_at_unix_secs" xml:"erased_at_unix_secs" required:"true"`
	// Whether the agent's memory is off for this user in future conversations.
	OptedOut        bool `json:"opted_out" xml:"opted_out" required:"true"`
	extraProperties map[string]interface{}
}

func (e *EraseUserMemoryResponseModel) GetErasedAtUnixSecs() (value int) {
	if e == nil {
		return
	}
	return e.ErasedAtUnixSecs
}

func (e *EraseUserMemoryResponseModel) GetOptedOut() (value bool) {
	if e == nil {
		return
	}
	return e.OptedOut
}

func (e *EraseUserMemoryResponseModel) SetErasedAtUnixSecs(erasedAtUnixSecs int) {
	e.ErasedAtUnixSecs = erasedAtUnixSecs
}

func (e *EraseUserMemoryResponseModel) SetOptedOut(optedOut bool) {
	e.OptedOut = optedOut
}

func (e *EraseUserMemoryResponseModel) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e EraseUserMemoryResponseModel) String() string {
	jsonData, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return "error converting struct: EraseUserMemoryResponseModel to string"
	}
	return string(jsonData)
}

func (e *EraseUserMemoryResponseModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, e); err != nil {
		return err
	}
	type alias EraseUserMemoryResponseModel
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*e = EraseUserMemoryResponseModel(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	return nil
}

func (e *EraseUserMemoryResponseModel) MarshalJSON() ([]byte, error) {
	type embed EraseUserMemoryResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	return json.Marshal(marshaler)
}
