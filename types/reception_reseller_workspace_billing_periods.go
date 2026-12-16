package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionResellerWorkspaceBillingPeriods struct {
	WorkspaceId  string `json:"workspace_id" xml:"workspace_id" required:"true"`
	BusinessName string `json:"business_name" xml:"business_name" required:"true"`
	// Your own key-value pairs for the workspace.
	Metadata map[string]string `json:"metadata,omitempty"`
	// Closed periods, newest first.
	Periods         []*ReceptionResellerBillingPeriod `json:"periods" xml:"periods" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionResellerWorkspaceBillingPeriods) GetWorkspaceId() (value string) {
	if r == nil {
		return
	}
	return r.WorkspaceId
}

func (r *ReceptionResellerWorkspaceBillingPeriods) GetBusinessName() (value string) {
	if r == nil {
		return
	}
	return r.BusinessName
}

func (r *ReceptionResellerWorkspaceBillingPeriods) GetMetadata() (value map[string]string) {
	if r == nil {
		return
	}
	return r.Metadata
}

func (r *ReceptionResellerWorkspaceBillingPeriods) GetPeriods() (value []*ReceptionResellerBillingPeriod) {
	if r == nil {
		return
	}
	return r.Periods
}

func (r *ReceptionResellerWorkspaceBillingPeriods) SetWorkspaceId(workspaceId string) {
	r.WorkspaceId = workspaceId
}

func (r *ReceptionResellerWorkspaceBillingPeriods) SetBusinessName(businessName string) {
	r.BusinessName = businessName
}

func (r *ReceptionResellerWorkspaceBillingPeriods) SetMetadata(metadata map[string]string) {
	r.Metadata = metadata
}

func (r *ReceptionResellerWorkspaceBillingPeriods) SetPeriods(periods []*ReceptionResellerBillingPeriod) {
	r.Periods = periods
}

func (r *ReceptionResellerWorkspaceBillingPeriods) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionResellerWorkspaceBillingPeriods) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionResellerWorkspaceBillingPeriods to string"
	}
	return string(jsonData)
}

func (r *ReceptionResellerWorkspaceBillingPeriods) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ReceptionResellerWorkspaceBillingPeriods
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ReceptionResellerWorkspaceBillingPeriods(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ReceptionResellerWorkspaceBillingPeriods) MarshalJSON() ([]byte, error) {
	type embed ReceptionResellerWorkspaceBillingPeriods
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
