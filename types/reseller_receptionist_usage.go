package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerReceptionistUsage struct {
	Channels  []*ResellerChannelUsage  `json:"channels" xml:"channels" required:"true"`
	LlmTokens []*ResellerLlmTokenUsage `json:"llm_tokens" xml:"llm_tokens" required:"true"`
	// The receptionist; null for usage recorded before receptionists were stored.
	AgentId         *string `json:"agent_id" xml:"agent_id" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ResellerReceptionistUsage) GetChannels() (value []*ResellerChannelUsage) {
	if r == nil {
		return
	}
	return r.Channels
}

func (r *ResellerReceptionistUsage) GetLlmTokens() (value []*ResellerLlmTokenUsage) {
	if r == nil {
		return
	}
	return r.LlmTokens
}

func (r *ResellerReceptionistUsage) GetAgentId() (value *string) {
	if r == nil {
		return
	}
	return r.AgentId
}

func (r *ResellerReceptionistUsage) SetChannels(channels []*ResellerChannelUsage) {
	r.Channels = channels
}

func (r *ResellerReceptionistUsage) SetLlmTokens(llmTokens []*ResellerLlmTokenUsage) {
	r.LlmTokens = llmTokens
}

func (r *ResellerReceptionistUsage) SetAgentId(agentId *string) {
	r.AgentId = agentId
}

func (r *ResellerReceptionistUsage) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerReceptionistUsage) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerReceptionistUsage to string"
	}
	return string(jsonData)
}

func (r *ResellerReceptionistUsage) UnmarshalJSON(data []byte) error {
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

func (r *ResellerReceptionistUsage) MarshalJSON() ([]byte, error) {
	type embed ResellerReceptionistUsage
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
