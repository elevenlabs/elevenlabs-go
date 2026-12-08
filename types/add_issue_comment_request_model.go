package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type AddIssueCommentRequestModel struct {
	// A comment discussing how to resolve the agent issue.
	Comment string `json:"comment" xml:"comment" required:"true" maxLength:"10000" minLength:"1"`
}

func (a *AddIssueCommentRequestModel) GetComment() (value string) {
	if a == nil {
		return
	}
	return a.Comment
}

func (a *AddIssueCommentRequestModel) SetComment(comment string) {
	a.Comment = comment
}

func (a *AddIssueCommentRequestModel) GetExtraProperties() map[string]interface{} {
	return nil
}

func (a AddIssueCommentRequestModel) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AddIssueCommentRequestModel to string"
	}
	return string(jsonData)
}

func (a *AddIssueCommentRequestModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, a); err != nil {
		return err
	}
	type alias AddIssueCommentRequestModel
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*a = AddIssueCommentRequestModel(tmp)
	return nil
}

func (a *AddIssueCommentRequestModel) MarshalJSON() ([]byte, error) {
	type embed AddIssueCommentRequestModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
