package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerWorkspaceUsage struct {
	Channels     []*ResellerChannelUsage  `json:"channels" xml:"channels" required:"true"`
	LlmTokens    []*ResellerLlmTokenUsage `json:"llm_tokens" xml:"llm_tokens" required:"true"`
	WorkspaceId  string                   `json:"workspace_id" xml:"workspace_id" required:"true"`
	BusinessName string                   `json:"business_name" xml:"business_name" required:"true"`
	// Your own key-value pairs for the workspace.
	Metadata map[string]string `json:"metadata,omitempty"`
	// Numbers assigned to the business's receptionists now.
	PhoneNumbers []string `json:"phone_numbers" xml:"phone_numbers" required:"true"`
	// The business's totals split by receptionist.
	Receptionists   []*ResellerReceptionistUsage `json:"receptionists" xml:"receptionists" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ResellerWorkspaceUsage) GetChannels() (value []*ResellerChannelUsage) {
	if r == nil {
		return
	}
	return r.Channels
}

func (r *ResellerWorkspaceUsage) GetLlmTokens() (value []*ResellerLlmTokenUsage) {
	if r == nil {
		return
	}
	return r.LlmTokens
}

func (r *ResellerWorkspaceUsage) GetWorkspaceId() (value string) {
	if r == nil {
		return
	}
	return r.WorkspaceId
}

func (r *ResellerWorkspaceUsage) GetBusinessName() (value string) {
	if r == nil {
		return
	}
	return r.BusinessName
}

func (r *ResellerWorkspaceUsage) GetMetadata() (value map[string]string) {
	if r == nil {
		return
	}
	return r.Metadata
}

func (r *ResellerWorkspaceUsage) GetPhoneNumbers() (value []string) {
	if r == nil {
		return
	}
	return r.PhoneNumbers
}

func (r *ResellerWorkspaceUsage) GetReceptionists() (value []*ResellerReceptionistUsage) {
	if r == nil {
		return
	}
	return r.Receptionists
}

func (r *ResellerWorkspaceUsage) SetChannels(channels []*ResellerChannelUsage) {
	r.Channels = channels
}

func (r *ResellerWorkspaceUsage) SetLlmTokens(llmTokens []*ResellerLlmTokenUsage) {
	r.LlmTokens = llmTokens
}

func (r *ResellerWorkspaceUsage) SetWorkspaceId(workspaceId string) {
	r.WorkspaceId = workspaceId
}

func (r *ResellerWorkspaceUsage) SetBusinessName(businessName string) {
	r.BusinessName = businessName
}

func (r *ResellerWorkspaceUsage) SetMetadata(metadata map[string]string) {
	r.Metadata = metadata
}

func (r *ResellerWorkspaceUsage) SetPhoneNumbers(phoneNumbers []string) {
	r.PhoneNumbers = phoneNumbers
}

func (r *ResellerWorkspaceUsage) SetReceptionists(receptionists []*ResellerReceptionistUsage) {
	r.Receptionists = receptionists
}

func (r *ResellerWorkspaceUsage) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerWorkspaceUsage) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerWorkspaceUsage to string"
	}
	return string(jsonData)
}

func (r *ResellerWorkspaceUsage) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ResellerWorkspaceUsage
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ResellerWorkspaceUsage(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ResellerWorkspaceUsage) MarshalJSON() ([]byte, error) {
	type embed ResellerWorkspaceUsage
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
