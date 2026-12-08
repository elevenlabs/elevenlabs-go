package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type IssuePriorityChangeResponseModel struct {
	Priority          *AgentIssuePriority `json:"priority" xml:"priority" required:"true"`
	ChangedByUserId   string              `json:"changed_by_user_id" xml:"changed_by_user_id" required:"true"`
	ChangedAtUnixSecs int                 `json:"changed_at_unix_secs" xml:"changed_at_unix_secs" required:"true"`
	extraProperties   map[string]interface{}
}

func (i *IssuePriorityChangeResponseModel) GetPriority() (value *AgentIssuePriority) {
	if i == nil {
		return
	}
	return i.Priority
}

func (i *IssuePriorityChangeResponseModel) GetChangedByUserId() (value string) {
	if i == nil {
		return
	}
	return i.ChangedByUserId
}

func (i *IssuePriorityChangeResponseModel) GetChangedAtUnixSecs() (value int) {
	if i == nil {
		return
	}
	return i.ChangedAtUnixSecs
}

func (i *IssuePriorityChangeResponseModel) SetPriority(priority *AgentIssuePriority) {
	i.Priority = priority
}

func (i *IssuePriorityChangeResponseModel) SetChangedByUserId(changedByUserId string) {
	i.ChangedByUserId = changedByUserId
}

func (i *IssuePriorityChangeResponseModel) SetChangedAtUnixSecs(changedAtUnixSecs int) {
	i.ChangedAtUnixSecs = changedAtUnixSecs
}

func (i *IssuePriorityChangeResponseModel) GetExtraProperties() map[string]interface{} {
	if i == nil {
		return nil
	}
	return i.extraProperties
}

func (i IssuePriorityChangeResponseModel) String() string {
	jsonData, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return "error converting struct: IssuePriorityChangeResponseModel to string"
	}
	return string(jsonData)
}

func (i *IssuePriorityChangeResponseModel) UnmarshalJSON(data []byte) error {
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

func (i *IssuePriorityChangeResponseModel) MarshalJSON() ([]byte, error) {
	type embed IssuePriorityChangeResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*i),
	}
	return json.Marshal(marshaler)
}
