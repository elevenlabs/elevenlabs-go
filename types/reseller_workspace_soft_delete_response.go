package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerWorkspaceSoftDeleteResponse struct {
	WorkspaceId string `json:"workspace_id" xml:"workspace_id" required:"true"`
	// Always true: the workspace no longer appears in the reseller's workspace list.
	IsDeleted       bool `json:"is_deleted" xml:"is_deleted" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ResellerWorkspaceSoftDeleteResponse) GetWorkspaceId() (value string) {
	if r == nil {
		return
	}
	return r.WorkspaceId
}

func (r *ResellerWorkspaceSoftDeleteResponse) GetIsDeleted() (value bool) {
	if r == nil {
		return
	}
	return r.IsDeleted
}

func (r *ResellerWorkspaceSoftDeleteResponse) SetWorkspaceId(workspaceId string) {
	r.WorkspaceId = workspaceId
}

func (r *ResellerWorkspaceSoftDeleteResponse) SetIsDeleted(isDeleted bool) {
	r.IsDeleted = isDeleted
}

func (r *ResellerWorkspaceSoftDeleteResponse) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerWorkspaceSoftDeleteResponse) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerWorkspaceSoftDeleteResponse to string"
	}
	return string(jsonData)
}

func (r *ResellerWorkspaceSoftDeleteResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ResellerWorkspaceSoftDeleteResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ResellerWorkspaceSoftDeleteResponse(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ResellerWorkspaceSoftDeleteResponse) MarshalJSON() ([]byte, error) {
	type embed ResellerWorkspaceSoftDeleteResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
