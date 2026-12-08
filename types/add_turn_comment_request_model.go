package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type AddTurnCommentRequestModel struct {
	// Zero-based index of the transcript turn this comment refers to.
	TurnIndex int `json:"turn_index" xml:"turn_index" required:"true" min:"0"`
	// What went wrong at this turn.
	Comment string `json:"comment" xml:"comment" required:"true" maxLength:"10000" minLength:"1"`
}

func (a *AddTurnCommentRequestModel) GetTurnIndex() (value int) {
	if a == nil {
		return
	}
	return a.TurnIndex
}

func (a *AddTurnCommentRequestModel) GetComment() (value string) {
	if a == nil {
		return
	}
	return a.Comment
}

func (a *AddTurnCommentRequestModel) SetTurnIndex(turnIndex int) {
	a.TurnIndex = turnIndex
}

func (a *AddTurnCommentRequestModel) SetComment(comment string) {
	a.Comment = comment
}

func (a *AddTurnCommentRequestModel) GetExtraProperties() map[string]interface{} {
	return nil
}

func (a AddTurnCommentRequestModel) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AddTurnCommentRequestModel to string"
	}
	return string(jsonData)
}

func (a *AddTurnCommentRequestModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, a); err != nil {
		return err
	}
	type alias AddTurnCommentRequestModel
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*a = AddTurnCommentRequestModel(tmp)
	return nil
}

func (a *AddTurnCommentRequestModel) MarshalJSON() ([]byte, error) {
	type embed AddTurnCommentRequestModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
