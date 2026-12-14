package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionResellerWorkspacesBillingPeriodsResponse struct {
	Workspaces      []*ReceptionResellerWorkspaceBillingPeriods `json:"workspaces" xml:"workspaces" required:"true"`
	NextCursor      *string                                     `json:"next_cursor,omitempty" xml:"next_cursor,omitempty"`
	HasMore         *bool                                       `json:"has_more,omitempty" xml:"has_more,omitempty"`
	extraProperties map[string]interface{}
}

func (r *ReceptionResellerWorkspacesBillingPeriodsResponse) GetWorkspaces() (value []*ReceptionResellerWorkspaceBillingPeriods) {
	if r == nil {
		return
	}
	return r.Workspaces
}

func (r *ReceptionResellerWorkspacesBillingPeriodsResponse) GetNextCursor() (value *string) {
	if r == nil {
		return
	}
	return r.NextCursor
}

func (r *ReceptionResellerWorkspacesBillingPeriodsResponse) GetHasMore() (value *bool) {
	if r == nil {
		return
	}
	return r.HasMore
}

func (r *ReceptionResellerWorkspacesBillingPeriodsResponse) SetWorkspaces(workspaces []*ReceptionResellerWorkspaceBillingPeriods) {
	r.Workspaces = workspaces
}

func (r *ReceptionResellerWorkspacesBillingPeriodsResponse) SetNextCursor(nextCursor *string) {
	r.NextCursor = nextCursor
}

func (r *ReceptionResellerWorkspacesBillingPeriodsResponse) SetHasMore(hasMore *bool) {
	r.HasMore = hasMore
}

func (r *ReceptionResellerWorkspacesBillingPeriodsResponse) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionResellerWorkspacesBillingPeriodsResponse) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionResellerWorkspacesBillingPeriodsResponse to string"
	}
	return string(jsonData)
}

func (r *ReceptionResellerWorkspacesBillingPeriodsResponse) UnmarshalJSON(data []byte) error {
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

func (r *ReceptionResellerWorkspacesBillingPeriodsResponse) MarshalJSON() ([]byte, error) {
	type embed ReceptionResellerWorkspacesBillingPeriodsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
