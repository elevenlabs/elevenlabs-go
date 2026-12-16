package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// End the call when the agent detects a voicemail greeting instead of a human.
//
// The agent can leave a spoken message before hanging up, run a saved tool
// after the call ends, do both, or do neither.
type VoicemailDetectionToolConfig struct {
	// Optional message to leave on voicemail when detected. If not provided, the call will end immediately when voicemail is detected. Supports dynamic variables (e.g., {{system__time}}, {{system__call_duration_secs}}, {{custom_variable}}).
	VoicemailMessage *string `json:"voicemail_message,omitempty" xml:"voicemail_message,omitempty"`
	// ID of an existing workspace webhook, integration webhook, or code tool. Set this on the agent, not a workflow node. When voicemail is detected, the agent collects the tool's inputs and runs it after the call ends, even if no voicemail_message is set. For example, select a tool that sends the recipient a WhatsApp message. Set to null for no follow-up. The tool does not run in simulations or in workspaces that require PCI compliance.
	FollowUpToolId  *string `json:"follow_up_tool_id,omitempty" xml:"follow_up_tool_id,omitempty"`
	extraProperties map[string]interface{}
}

func (v *VoicemailDetectionToolConfig) GetVoicemailMessage() (value *string) {
	if v == nil {
		return
	}
	return v.VoicemailMessage
}

func (v *VoicemailDetectionToolConfig) GetFollowUpToolId() (value *string) {
	if v == nil {
		return
	}
	return v.FollowUpToolId
}

func (v *VoicemailDetectionToolConfig) SetVoicemailMessage(voicemailMessage *string) {
	v.VoicemailMessage = voicemailMessage
}

func (v *VoicemailDetectionToolConfig) SetFollowUpToolId(followUpToolId *string) {
	v.FollowUpToolId = followUpToolId
}

func (v *VoicemailDetectionToolConfig) GetExtraProperties() map[string]interface{} {
	if v == nil {
		return nil
	}
	return v.extraProperties
}

func (v VoicemailDetectionToolConfig) String() string {
	jsonData, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "error converting struct: VoicemailDetectionToolConfig to string"
	}
	return string(jsonData)
}

func (v *VoicemailDetectionToolConfig) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, v); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *v, "system_tool_type")
	if err != nil {
		return err
	}
	v.extraProperties = extraProperties
	return nil
}

func (v *VoicemailDetectionToolConfig) MarshalJSON() ([]byte, error) {
	type embed VoicemailDetectionToolConfig
	var marshaler = struct {
		embed
	}{
		embed: embed(*v),
	}
	return json.Marshal(marshaler)
}
