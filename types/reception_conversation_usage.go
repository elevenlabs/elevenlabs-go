package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// The conversation's usage, in the same shape as the usage API.
type ReceptionConversationUsage struct {
	Channels  []*ResellerChannelUsage  `json:"channels" xml:"channels" required:"true"`
	LlmTokens []*ResellerLlmTokenUsage `json:"llm_tokens" xml:"llm_tokens" required:"true"`
	// Where the usage stood against the plan's allowance; null when the conversation drew nothing or ended before this was recorded.
	State           *ReceptionUsageState `json:"state" xml:"state" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionConversationUsage) GetChannels() (value []*ResellerChannelUsage) {
	if r == nil {
		return
	}
	return r.Channels
}

func (r *ReceptionConversationUsage) GetLlmTokens() (value []*ResellerLlmTokenUsage) {
	if r == nil {
		return
	}
	return r.LlmTokens
}

func (r *ReceptionConversationUsage) GetState() (value *ReceptionUsageState) {
	if r == nil {
		return
	}
	return r.State
}

func (r *ReceptionConversationUsage) SetChannels(channels []*ResellerChannelUsage) {
	r.Channels = channels
}

func (r *ReceptionConversationUsage) SetLlmTokens(llmTokens []*ResellerLlmTokenUsage) {
	r.LlmTokens = llmTokens
}

func (r *ReceptionConversationUsage) SetState(state *ReceptionUsageState) {
	r.State = state
}

func (r *ReceptionConversationUsage) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionConversationUsage) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionConversationUsage to string"
	}
	return string(jsonData)
}

func (r *ReceptionConversationUsage) UnmarshalJSON(data []byte) error {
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

func (r *ReceptionConversationUsage) MarshalJSON() ([]byte, error) {
	type embed ReceptionConversationUsage
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
