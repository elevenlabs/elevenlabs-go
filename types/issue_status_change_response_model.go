package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type IssueStatusChangeResponseModel struct {
	Status            AgentIssueStatus `json:"status" xml:"status" required:"true"`
	ChangedByUserId   *string          `json:"changed_by_user_id" xml:"changed_by_user_id" required:"true"`
	ChangedAtUnixSecs int              `json:"changed_at_unix_secs" xml:"changed_at_unix_secs" required:"true"`
	extraProperties   map[string]interface{}
}

func (i *IssueStatusChangeResponseModel) GetStatus() (value AgentIssueStatus) {
	if i == nil {
		return
	}
	return i.Status
}

func (i *IssueStatusChangeResponseModel) GetChangedByUserId() (value *string) {
	if i == nil {
		return
	}
	return i.ChangedByUserId
}

func (i *IssueStatusChangeResponseModel) GetChangedAtUnixSecs() (value int) {
	if i == nil {
		return
	}
	return i.ChangedAtUnixSecs
}

func (i *IssueStatusChangeResponseModel) SetStatus(status AgentIssueStatus) {
	i.Status = status
}

func (i *IssueStatusChangeResponseModel) SetChangedByUserId(changedByUserId *string) {
	i.ChangedByUserId = changedByUserId
}

func (i *IssueStatusChangeResponseModel) SetChangedAtUnixSecs(changedAtUnixSecs int) {
	i.ChangedAtUnixSecs = changedAtUnixSecs
}

func (i *IssueStatusChangeResponseModel) GetExtraProperties() map[string]interface{} {
	if i == nil {
		return nil
	}
	return i.extraProperties
}

func (i IssueStatusChangeResponseModel) String() string {
	jsonData, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return "error converting struct: IssueStatusChangeResponseModel to string"
	}
	return string(jsonData)
}

func (i *IssueStatusChangeResponseModel) UnmarshalJSON(data []byte) error {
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

func (i *IssueStatusChangeResponseModel) MarshalJSON() ([]byte, error) {
	type embed IssueStatusChangeResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*i),
	}
	return json.Marshal(marshaler)
}
