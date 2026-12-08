package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type CreateTeamInviteRequest struct {
	// ID of the customer workspace. Returned when you provision one; list them with `GET /v1/reception/reseller/workspaces`.
	WorkspaceId string `json:"-" url:"-"`
	// The email address to invite.
	Email string `json:"email" xml:"email" required:"true" maxLength:"254" minLength:"1"`
	// The role the invitee joins with: 'workspace_admin' or 'workspace_member'.
	Role *CreateTeamInviteRequestRole `json:"role,omitempty" xml:"role,omitempty"`
}

func (c *CreateTeamInviteRequest) GetWorkspaceId() (value string) {
	if c == nil {
		return
	}
	return c.WorkspaceId
}

func (c *CreateTeamInviteRequest) GetEmail() (value string) {
	if c == nil {
		return
	}
	return c.Email
}

func (c *CreateTeamInviteRequest) GetRole() (value *CreateTeamInviteRequestRole) {
	if c == nil {
		return
	}
	return c.Role
}

func (c *CreateTeamInviteRequest) SetWorkspaceId(workspaceId string) {
	c.WorkspaceId = workspaceId
}

func (c *CreateTeamInviteRequest) SetEmail(email string) {
	c.Email = email
}

func (c *CreateTeamInviteRequest) SetRole(role *CreateTeamInviteRequestRole) {
	c.Role = role
}

func (c *CreateTeamInviteRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (c CreateTeamInviteRequest) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: CreateTeamInviteRequest to string"
	}
	return string(jsonData)
}

func (c *CreateTeamInviteRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, c); err != nil {
		return err
	}
	type alias CreateTeamInviteRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*c = CreateTeamInviteRequest(tmp)
	return nil
}

func (c *CreateTeamInviteRequest) MarshalJSON() ([]byte, error) {
	type embed CreateTeamInviteRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
