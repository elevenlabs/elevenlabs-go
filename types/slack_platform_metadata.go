package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type SlackPlatformMetadata struct {
	ChannelId        string  `json:"channel_id" xml:"channel_id" required:"true"`
	ThreadTs         string  `json:"thread_ts" xml:"thread_ts" required:"true"`
	SlackUserId      string  `json:"slack_user_id" xml:"slack_user_id" required:"true"`
	TeamId           string  `json:"team_id" xml:"team_id" required:"true"`
	TriggerMessageTs string  `json:"trigger_message_ts" xml:"trigger_message_ts" required:"true"`
	ChannelType      *string `json:"channel_type" xml:"channel_type" required:"true"`
	extraProperties  map[string]interface{}
}

func (s *SlackPlatformMetadata) GetChannelId() (value string) {
	if s == nil {
		return
	}
	return s.ChannelId
}

func (s *SlackPlatformMetadata) GetThreadTs() (value string) {
	if s == nil {
		return
	}
	return s.ThreadTs
}

func (s *SlackPlatformMetadata) GetSlackUserId() (value string) {
	if s == nil {
		return
	}
	return s.SlackUserId
}

func (s *SlackPlatformMetadata) GetTeamId() (value string) {
	if s == nil {
		return
	}
	return s.TeamId
}

func (s *SlackPlatformMetadata) GetTriggerMessageTs() (value string) {
	if s == nil {
		return
	}
	return s.TriggerMessageTs
}

func (s *SlackPlatformMetadata) GetChannelType() (value *string) {
	if s == nil {
		return
	}
	return s.ChannelType
}

func (s *SlackPlatformMetadata) SetChannelId(channelId string) {
	s.ChannelId = channelId
}

func (s *SlackPlatformMetadata) SetThreadTs(threadTs string) {
	s.ThreadTs = threadTs
}

func (s *SlackPlatformMetadata) SetSlackUserId(slackUserId string) {
	s.SlackUserId = slackUserId
}

func (s *SlackPlatformMetadata) SetTeamId(teamId string) {
	s.TeamId = teamId
}

func (s *SlackPlatformMetadata) SetTriggerMessageTs(triggerMessageTs string) {
	s.TriggerMessageTs = triggerMessageTs
}

func (s *SlackPlatformMetadata) SetChannelType(channelType *string) {
	s.ChannelType = channelType
}

func (s *SlackPlatformMetadata) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s SlackPlatformMetadata) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SlackPlatformMetadata to string"
	}
	return string(jsonData)
}

func (s *SlackPlatformMetadata) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, s); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *s, "conversation_initiation_source")
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	return nil
}

func (s *SlackPlatformMetadata) MarshalJSON() ([]byte, error) {
	type embed SlackPlatformMetadata
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	return json.Marshal(marshaler)
}
