package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionConversationDetail struct {
	ConversationId string `json:"conversation_id" xml:"conversation_id" required:"true"`
	WorkspaceId    string `json:"workspace_id" xml:"workspace_id" required:"true"`
	// The receptionist that took the conversation.
	AgentId string       `json:"agent_id" xml:"agent_id" required:"true"`
	Channel UsageChannel `json:"channel" xml:"channel" required:"true"`
	// Null off the phone.
	Direction *ReceptionConversationDetailDirection `json:"direction" xml:"direction" required:"true"`
	// The telephony provider's id for the inbound leg, e.g. the Twilio CallSid; null off the phone.
	CallSid           *string                           `json:"call_sid" xml:"call_sid" required:"true"`
	Status            ReceptionConversationDetailStatus `json:"status" xml:"status" required:"true"`
	StartTimeUnixSecs int                               `json:"start_time_unix_secs" xml:"start_time_unix_secs" required:"true"`
	CallDurationSecs  int                               `json:"call_duration_secs" xml:"call_duration_secs" required:"true"`
	// The conversation's usage, in the same shape as the usage API.
	Usage              *ReceptionConversationUsage    `json:"usage" xml:"usage" required:"true"`
	Analysis           *ReceptionConversationAnalysis `json:"analysis" xml:"analysis" required:"true"`
	RecordingAvailable bool                           `json:"recording_available" xml:"recording_available" required:"true"`
	Transcript         []*ReceptionTranscriptTurn     `json:"transcript" xml:"transcript" required:"true"`
	// Messages the caller left on the conversation.
	Messages []*ReceptionConversationCallerMessage `json:"messages" xml:"messages" required:"true"`
	// Questions the receptionist could not answer on the conversation.
	KnowledgeGaps   []*ReceptionConversationKnowledgeGap `json:"knowledge_gaps" xml:"knowledge_gaps" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionConversationDetail) GetConversationId() (value string) {
	if r == nil {
		return
	}
	return r.ConversationId
}

func (r *ReceptionConversationDetail) GetWorkspaceId() (value string) {
	if r == nil {
		return
	}
	return r.WorkspaceId
}

func (r *ReceptionConversationDetail) GetAgentId() (value string) {
	if r == nil {
		return
	}
	return r.AgentId
}

func (r *ReceptionConversationDetail) GetChannel() (value UsageChannel) {
	if r == nil {
		return
	}
	return r.Channel
}

func (r *ReceptionConversationDetail) GetDirection() (value *ReceptionConversationDetailDirection) {
	if r == nil {
		return
	}
	return r.Direction
}

func (r *ReceptionConversationDetail) GetCallSid() (value *string) {
	if r == nil {
		return
	}
	return r.CallSid
}

func (r *ReceptionConversationDetail) GetStatus() (value ReceptionConversationDetailStatus) {
	if r == nil {
		return
	}
	return r.Status
}

func (r *ReceptionConversationDetail) GetStartTimeUnixSecs() (value int) {
	if r == nil {
		return
	}
	return r.StartTimeUnixSecs
}

func (r *ReceptionConversationDetail) GetCallDurationSecs() (value int) {
	if r == nil {
		return
	}
	return r.CallDurationSecs
}

func (r *ReceptionConversationDetail) GetUsage() (value *ReceptionConversationUsage) {
	if r == nil {
		return
	}
	return r.Usage
}

func (r *ReceptionConversationDetail) GetAnalysis() (value *ReceptionConversationAnalysis) {
	if r == nil {
		return
	}
	return r.Analysis
}

func (r *ReceptionConversationDetail) GetRecordingAvailable() (value bool) {
	if r == nil {
		return
	}
	return r.RecordingAvailable
}

func (r *ReceptionConversationDetail) GetTranscript() (value []*ReceptionTranscriptTurn) {
	if r == nil {
		return
	}
	return r.Transcript
}

func (r *ReceptionConversationDetail) GetMessages() (value []*ReceptionConversationCallerMessage) {
	if r == nil {
		return
	}
	return r.Messages
}

func (r *ReceptionConversationDetail) GetKnowledgeGaps() (value []*ReceptionConversationKnowledgeGap) {
	if r == nil {
		return
	}
	return r.KnowledgeGaps
}

func (r *ReceptionConversationDetail) SetConversationId(conversationId string) {
	r.ConversationId = conversationId
}

func (r *ReceptionConversationDetail) SetWorkspaceId(workspaceId string) {
	r.WorkspaceId = workspaceId
}

func (r *ReceptionConversationDetail) SetAgentId(agentId string) {
	r.AgentId = agentId
}

func (r *ReceptionConversationDetail) SetChannel(channel UsageChannel) {
	r.Channel = channel
}

func (r *ReceptionConversationDetail) SetDirection(direction *ReceptionConversationDetailDirection) {
	r.Direction = direction
}

func (r *ReceptionConversationDetail) SetCallSid(callSid *string) {
	r.CallSid = callSid
}

func (r *ReceptionConversationDetail) SetStatus(status ReceptionConversationDetailStatus) {
	r.Status = status
}

func (r *ReceptionConversationDetail) SetStartTimeUnixSecs(startTimeUnixSecs int) {
	r.StartTimeUnixSecs = startTimeUnixSecs
}

func (r *ReceptionConversationDetail) SetCallDurationSecs(callDurationSecs int) {
	r.CallDurationSecs = callDurationSecs
}

func (r *ReceptionConversationDetail) SetUsage(usage *ReceptionConversationUsage) {
	r.Usage = usage
}

func (r *ReceptionConversationDetail) SetAnalysis(analysis *ReceptionConversationAnalysis) {
	r.Analysis = analysis
}

func (r *ReceptionConversationDetail) SetRecordingAvailable(recordingAvailable bool) {
	r.RecordingAvailable = recordingAvailable
}

func (r *ReceptionConversationDetail) SetTranscript(transcript []*ReceptionTranscriptTurn) {
	r.Transcript = transcript
}

func (r *ReceptionConversationDetail) SetMessages(messages []*ReceptionConversationCallerMessage) {
	r.Messages = messages
}

func (r *ReceptionConversationDetail) SetKnowledgeGaps(knowledgeGaps []*ReceptionConversationKnowledgeGap) {
	r.KnowledgeGaps = knowledgeGaps
}

func (r *ReceptionConversationDetail) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionConversationDetail) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionConversationDetail to string"
	}
	return string(jsonData)
}

func (r *ReceptionConversationDetail) UnmarshalJSON(data []byte) error {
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

func (r *ReceptionConversationDetail) MarshalJSON() ([]byte, error) {
	type embed ReceptionConversationDetail
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
