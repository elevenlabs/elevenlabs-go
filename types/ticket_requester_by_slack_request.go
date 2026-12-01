package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type TicketRequesterBySlackRequest struct {
	TeamId          string  `json:"team_id" xml:"team_id" required:"true" minLength:"1"`
	UserId          string  `json:"user_id" xml:"user_id" required:"true" minLength:"1"`
	FullName        *string `json:"full_name,omitempty" xml:"full_name,omitempty" minLength:"1"`
	extraProperties map[string]interface{}
}

func (t *TicketRequesterBySlackRequest) GetTeamId() (value string) {
	if t == nil {
		return
	}
	return t.TeamId
}

func (t *TicketRequesterBySlackRequest) GetUserId() (value string) {
	if t == nil {
		return
	}
	return t.UserId
}

func (t *TicketRequesterBySlackRequest) GetFullName() (value *string) {
	if t == nil {
		return
	}
	return t.FullName
}

func (t *TicketRequesterBySlackRequest) SetTeamId(teamId string) {
	t.TeamId = teamId
}

func (t *TicketRequesterBySlackRequest) SetUserId(userId string) {
	t.UserId = userId
}

func (t *TicketRequesterBySlackRequest) SetFullName(fullName *string) {
	t.FullName = fullName
}

func (t *TicketRequesterBySlackRequest) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TicketRequesterBySlackRequest) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TicketRequesterBySlackRequest to string"
	}
	return string(jsonData)
}

func (t *TicketRequesterBySlackRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, t); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *t, "type")
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TicketRequesterBySlackRequest) MarshalJSON() ([]byte, error) {
	type embed TicketRequesterBySlackRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
