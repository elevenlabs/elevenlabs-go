package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionTranscriptTurn struct {
	Role            ReceptionTranscriptRole `json:"role" xml:"role" required:"true"`
	Message         string                  `json:"message" xml:"message" required:"true"`
	TimeInCallSecs  int                     `json:"time_in_call_secs" xml:"time_in_call_secs" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionTranscriptTurn) GetRole() (value ReceptionTranscriptRole) {
	if r == nil {
		return
	}
	return r.Role
}

func (r *ReceptionTranscriptTurn) GetMessage() (value string) {
	if r == nil {
		return
	}
	return r.Message
}

func (r *ReceptionTranscriptTurn) GetTimeInCallSecs() (value int) {
	if r == nil {
		return
	}
	return r.TimeInCallSecs
}

func (r *ReceptionTranscriptTurn) SetRole(role ReceptionTranscriptRole) {
	r.Role = role
}

func (r *ReceptionTranscriptTurn) SetMessage(message string) {
	r.Message = message
}

func (r *ReceptionTranscriptTurn) SetTimeInCallSecs(timeInCallSecs int) {
	r.TimeInCallSecs = timeInCallSecs
}

func (r *ReceptionTranscriptTurn) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionTranscriptTurn) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionTranscriptTurn to string"
	}
	return string(jsonData)
}

func (r *ReceptionTranscriptTurn) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ReceptionTranscriptTurn
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ReceptionTranscriptTurn(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ReceptionTranscriptTurn) MarshalJSON() ([]byte, error) {
	type embed ReceptionTranscriptTurn
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
