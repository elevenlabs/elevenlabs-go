package types

import (
	"fmt"
)

// The role the invitee joins with: 'workspace_admin' or 'workspace_member'.
type CreateTeamInviteRequestRole string

const (
	CreateTeamInviteRequestRoleWorkspaceAdmin  CreateTeamInviteRequestRole = "workspace_admin"
	CreateTeamInviteRequestRoleWorkspaceMember CreateTeamInviteRequestRole = "workspace_member"
)

func NewCreateTeamInviteRequestRoleFromString(s string) (CreateTeamInviteRequestRole, error) {
	switch s {
	case "workspace_admin":
		return CreateTeamInviteRequestRoleWorkspaceAdmin, nil
	case "workspace_member":
		return CreateTeamInviteRequestRoleWorkspaceMember, nil
	}
	var t CreateTeamInviteRequestRole
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e CreateTeamInviteRequestRole) Ptr() *CreateTeamInviteRequestRole {
	return &e
}
