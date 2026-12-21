package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionConversation struct {
	ConversationId string `json:"conversation_id" xml:"conversation_id" required:"true"`
	WorkspaceId    string `json:"workspace_id" xml:"workspace_id" required:"true"`
	// The receptionist that took the conversation.
	AgentId string       `json:"agent_id" xml:"agent_id" required:"true"`
	Channel UsageChannel `json:"channel" xml:"channel" required:"true"`
	// Null off the phone.
	Direction *ReceptionConversationDirection `json:"direction" xml:"direction" required:"true"`
	// The telephony provider's id for the inbound leg, e.g. the Twilio CallSid; null off the phone.
	CallSid           *string                     `json:"call_sid" xml:"call_sid" required:"true"`
	Status            ReceptionConversationStatus `json:"status" xml:"status" required:"true"`
	StartTimeUnixSecs int                         `json:"start_time_unix_secs" xml:"start_time_unix_secs" required:"true"`
	CallDurationSecs  int                         `json:"call_duration_secs" xml:"call_duration_secs" required:"true"`
	// The conversation's usage, in the same shape as the usage API.
	Usage           *ReceptionConversationUsage    `json:"usage" xml:"usage" required:"true"`
	Analysis        *ReceptionConversationAnalysis `json:"analysis" xml:"analysis" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionConversation) GetConversationId() (value string) {
	if r == nil {
		return
	}
	return r.ConversationId
}

func (r *ReceptionConversation) GetWorkspaceId() (value string) {
	if r == nil {
		return
	}
	return r.WorkspaceId
}

func (r *ReceptionConversation) GetAgentId() (value string) {
	if r == nil {
		return
	}
	return r.AgentId
}

func (r *ReceptionConversation) GetChannel() (value UsageChannel) {
	if r == nil {
		return
	}
	return r.Channel
}

func (r *ReceptionConversation) GetDirection() (value *ReceptionConversationDirection) {
	if r == nil {
		return
	}
	return r.Direction
}

func (r *ReceptionConversation) GetCallSid() (value *string) {
	if r == nil {
		return
	}
	return r.CallSid
}

func (r *ReceptionConversation) GetStatus() (value ReceptionConversationStatus) {
	if r == nil {
		return
	}
	return r.Status
}

func (r *ReceptionConversation) GetStartTimeUnixSecs() (value int) {
	if r == nil {
		return
	}
	return r.StartTimeUnixSecs
}

func (r *ReceptionConversation) GetCallDurationSecs() (value int) {
	if r == nil {
		return
	}
	return r.CallDurationSecs
}

func (r *ReceptionConversation) GetUsage() (value *ReceptionConversationUsage) {
	if r == nil {
		return
	}
	return r.Usage
}

func (r *ReceptionConversation) GetAnalysis() (value *ReceptionConversationAnalysis) {
	if r == nil {
		return
	}
	return r.Analysis
}

func (r *ReceptionConversation) SetConversationId(conversationId string) {
	r.ConversationId = conversationId
}

func (r *ReceptionConversation) SetWorkspaceId(workspaceId string) {
	r.WorkspaceId = workspaceId
}

func (r *ReceptionConversation) SetAgentId(agentId string) {
	r.AgentId = agentId
}

func (r *ReceptionConversation) SetChannel(channel UsageChannel) {
	r.Channel = channel
}

func (r *ReceptionConversation) SetDirection(direction *ReceptionConversationDirection) {
	r.Direction = direction
}

func (r *ReceptionConversation) SetCallSid(callSid *string) {
	r.CallSid = callSid
}

func (r *ReceptionConversation) SetStatus(status ReceptionConversationStatus) {
	r.Status = status
}

func (r *ReceptionConversation) SetStartTimeUnixSecs(startTimeUnixSecs int) {
	r.StartTimeUnixSecs = startTimeUnixSecs
}

func (r *ReceptionConversation) SetCallDurationSecs(callDurationSecs int) {
	r.CallDurationSecs = callDurationSecs
}

func (r *ReceptionConversation) SetUsage(usage *ReceptionConversationUsage) {
	r.Usage = usage
}

func (r *ReceptionConversation) SetAnalysis(analysis *ReceptionConversationAnalysis) {
	r.Analysis = analysis
}

func (r *ReceptionConversation) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionConversation) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionConversation to string"
	}
	return string(jsonData)
}

func (r *ReceptionConversation) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, r); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ReceptionConversation) MarshalJSON() ([]byte, error) {
	type embed ReceptionConversation
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
