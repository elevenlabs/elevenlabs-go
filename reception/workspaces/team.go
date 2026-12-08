package workspaces

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type BodySmbResellerResendWorkspaceInvite struct {
	// ID of the customer workspace. Returned when you provision one; list them with `GET /v1/reception/reseller/workspaces`.
	WorkspaceId string `json:"-" url:"-"`
	// Email address the invite was sent to.
	Email string `json:"email" xml:"email" required:"true"`
}

func (b *BodySmbResellerResendWorkspaceInvite) GetWorkspaceId() (value string) {
	if b == nil {
		return
	}
	return b.WorkspaceId
}

func (b *BodySmbResellerResendWorkspaceInvite) GetEmail() (value string) {
	if b == nil {
		return
	}
	return b.Email
}

func (b *BodySmbResellerResendWorkspaceInvite) SetWorkspaceId(workspaceId string) {
	b.WorkspaceId = workspaceId
}

func (b *BodySmbResellerResendWorkspaceInvite) SetEmail(email string) {
	b.Email = email
}

func (b *BodySmbResellerResendWorkspaceInvite) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodySmbResellerResendWorkspaceInvite) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodySmbResellerResendWorkspaceInvite to string"
	}
	return string(jsonData)
}

func (b *BodySmbResellerResendWorkspaceInvite) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, b); err != nil {
		return err
	}
	type alias BodySmbResellerResendWorkspaceInvite
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*b = BodySmbResellerResendWorkspaceInvite(tmp)
	return nil
}

func (b *BodySmbResellerResendWorkspaceInvite) MarshalJSON() ([]byte, error) {
	type embed BodySmbResellerResendWorkspaceInvite
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}

type BodySmbResellerRevokeWorkspaceInvite struct {
	// ID of the customer workspace. Returned when you provision one; list them with `GET /v1/reception/reseller/workspaces`.
	WorkspaceId string `json:"-" url:"-"`
	// Email address the invite was sent to.
	Email string `json:"email" xml:"email" required:"true"`
}

func (b *BodySmbResellerRevokeWorkspaceInvite) GetWorkspaceId() (value string) {
	if b == nil {
		return
	}
	return b.WorkspaceId
}

func (b *BodySmbResellerRevokeWorkspaceInvite) GetEmail() (value string) {
	if b == nil {
		return
	}
	return b.Email
}

func (b *BodySmbResellerRevokeWorkspaceInvite) SetWorkspaceId(workspaceId string) {
	b.WorkspaceId = workspaceId
}

func (b *BodySmbResellerRevokeWorkspaceInvite) SetEmail(email string) {
	b.Email = email
}

func (b *BodySmbResellerRevokeWorkspaceInvite) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodySmbResellerRevokeWorkspaceInvite) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodySmbResellerRevokeWorkspaceInvite to string"
	}
	return string(jsonData)
}

func (b *BodySmbResellerRevokeWorkspaceInvite) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, b); err != nil {
		return err
	}
	type alias BodySmbResellerRevokeWorkspaceInvite
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*b = BodySmbResellerRevokeWorkspaceInvite(tmp)
	return nil
}

func (b *BodySmbResellerRevokeWorkspaceInvite) MarshalJSON() ([]byte, error) {
	type embed BodySmbResellerRevokeWorkspaceInvite
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
