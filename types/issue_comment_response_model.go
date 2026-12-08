package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type IssueCommentResponseModel struct {
	Comment           string  `json:"comment" xml:"comment" required:"true"`
	CreatedAtUnixSecs int     `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	OwnerUserId       *string `json:"owner_user_id" xml:"owner_user_id" required:"true"`
	extraProperties   map[string]interface{}
}

func (i *IssueCommentResponseModel) GetComment() (value string) {
	if i == nil {
		return
	}
	return i.Comment
}

func (i *IssueCommentResponseModel) GetCreatedAtUnixSecs() (value int) {
	if i == nil {
		return
	}
	return i.CreatedAtUnixSecs
}

func (i *IssueCommentResponseModel) GetOwnerUserId() (value *string) {
	if i == nil {
		return
	}
	return i.OwnerUserId
}

func (i *IssueCommentResponseModel) SetComment(comment string) {
	i.Comment = comment
}

func (i *IssueCommentResponseModel) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	i.CreatedAtUnixSecs = createdAtUnixSecs
}

func (i *IssueCommentResponseModel) SetOwnerUserId(ownerUserId *string) {
	i.OwnerUserId = ownerUserId
}

func (i *IssueCommentResponseModel) GetExtraProperties() map[string]interface{} {
	if i == nil {
		return nil
	}
	return i.extraProperties
}

func (i IssueCommentResponseModel) String() string {
	jsonData, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return "error converting struct: IssueCommentResponseModel to string"
	}
	return string(jsonData)
}

func (i *IssueCommentResponseModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, i); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *i)
	if err != nil {
		return err
	}
	i.extraProperties = extraProperties
	return nil
}

func (i *IssueCommentResponseModel) MarshalJSON() ([]byte, error) {
	type embed IssueCommentResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*i),
	}
	return json.Marshal(marshaler)
}
