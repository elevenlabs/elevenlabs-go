package team

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	types "github.com/elevenlabs/elevenlabs-go/types"
	big "math/big"
)

type BodySmbCancelTeamInvite struct {
	// The customer workspace a reseller's API key acts on.
	XiWorkspaceId string `json:"-" url:"-" explode:"false" serializationStyle:"simple" headerParam:"xi-workspace-id" required:"true"`
	// Email address the pending invite was sent to.
	Email string `json:"email" xml:"email" required:"true"`
}

func (b *BodySmbCancelTeamInvite) GetXiWorkspaceId() (value string) {
	if b == nil {
		return
	}
	return b.XiWorkspaceId
}

func (b *BodySmbCancelTeamInvite) GetEmail() (value string) {
	if b == nil {
		return
	}
	return b.Email
}

func (b *BodySmbCancelTeamInvite) SetXiWorkspaceId(xiWorkspaceId string) {
	b.XiWorkspaceId = xiWorkspaceId
}

func (b *BodySmbCancelTeamInvite) SetEmail(email string) {
	b.Email = email
}

func (b *BodySmbCancelTeamInvite) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodySmbCancelTeamInvite) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodySmbCancelTeamInvite to string"
	}
	return string(jsonData)
}

func (b *BodySmbCancelTeamInvite) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, b); err != nil {
		return err
	}
	type alias BodySmbCancelTeamInvite
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*b = BodySmbCancelTeamInvite(tmp)
	return nil
}

func (b *BodySmbCancelTeamInvite) MarshalJSON() ([]byte, error) {
	type embed BodySmbCancelTeamInvite
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}

var (
	listInvitesRequestFieldXiWorkspaceId = big.NewInt(1 << 0)
)

type ListInvitesRequest struct {
	XiWorkspaceId string `json:"-" url:"xi-workspace-id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListInvitesRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetXiWorkspaceId sets the XiWorkspaceId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListInvitesRequest) SetXiWorkspaceId(xiWorkspaceId string) {
	l.XiWorkspaceId = xiWorkspaceId
	l.require(listInvitesRequestFieldXiWorkspaceId)
}

var (
	createInvitesRequestFieldXiWorkspaceId = big.NewInt(1 << 0)
)

type CreateInvitesRequest struct {
	XiWorkspaceId string `json:"-" url:"xi-workspace-id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int                       `json:"-" url:"-"`
	Body           *types.CreateTeamInviteRequest `json:"-" url:"-"`
}

func (c *CreateInvitesRequest) require(field *big.Int) {
	if c.explicitFields == nil {
		c.explicitFields = big.NewInt(0)
	}
	c.explicitFields.Or(c.explicitFields, field)
}

// SetXiWorkspaceId sets the XiWorkspaceId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateInvitesRequest) SetXiWorkspaceId(xiWorkspaceId string) {
	c.XiWorkspaceId = xiWorkspaceId
	c.require(createInvitesRequestFieldXiWorkspaceId)
}

func (c *CreateInvitesRequest) UnmarshalJSON(data []byte) error {
	body := new(types.CreateTeamInviteRequest)
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	c.Body = body
	return nil
}

func (c *CreateInvitesRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(c.Body)
}
