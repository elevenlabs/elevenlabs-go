package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerWorkspacesUsageResponse struct {
	StartUnix       int                       `json:"start_unix" xml:"start_unix" required:"true"`
	EndUnix         int                       `json:"end_unix" xml:"end_unix" required:"true"`
	Workspaces      []*ResellerWorkspaceUsage `json:"workspaces" xml:"workspaces" required:"true"`
	NextCursor      *string                   `json:"next_cursor,omitempty" xml:"next_cursor,omitempty"`
	HasMore         *bool                     `json:"has_more,omitempty" xml:"has_more,omitempty"`
	extraProperties map[string]interface{}
}

func (r *ResellerWorkspacesUsageResponse) GetStartUnix() (value int) {
	if r == nil {
		return
	}
	return r.StartUnix
}

func (r *ResellerWorkspacesUsageResponse) GetEndUnix() (value int) {
	if r == nil {
		return
	}
	return r.EndUnix
}

func (r *ResellerWorkspacesUsageResponse) GetWorkspaces() (value []*ResellerWorkspaceUsage) {
	if r == nil {
		return
	}
	return r.Workspaces
}

func (r *ResellerWorkspacesUsageResponse) GetNextCursor() (value *string) {
	if r == nil {
		return
	}
	return r.NextCursor
}

func (r *ResellerWorkspacesUsageResponse) GetHasMore() (value *bool) {
	if r == nil {
		return
	}
	return r.HasMore
}

func (r *ResellerWorkspacesUsageResponse) SetStartUnix(startUnix int) {
	r.StartUnix = startUnix
}

func (r *ResellerWorkspacesUsageResponse) SetEndUnix(endUnix int) {
	r.EndUnix = endUnix
}

func (r *ResellerWorkspacesUsageResponse) SetWorkspaces(workspaces []*ResellerWorkspaceUsage) {
	r.Workspaces = workspaces
}

func (r *ResellerWorkspacesUsageResponse) SetNextCursor(nextCursor *string) {
	r.NextCursor = nextCursor
}

func (r *ResellerWorkspacesUsageResponse) SetHasMore(hasMore *bool) {
	r.HasMore = hasMore
}

func (r *ResellerWorkspacesUsageResponse) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerWorkspacesUsageResponse) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerWorkspacesUsageResponse to string"
	}
	return string(jsonData)
}

func (r *ResellerWorkspacesUsageResponse) UnmarshalJSON(data []byte) error {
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

func (r *ResellerWorkspacesUsageResponse) MarshalJSON() ([]byte, error) {
	type embed ResellerWorkspacesUsageResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
