package customersupport

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	"github.com/elevenlabs/elevenlabs-go/types"
	big "math/big"
)

type CreateTicketSlaPolicyRequest struct {
	Name        string                              `json:"name" xml:"name" required:"true" maxLength:"120" minLength:"1"`
	Description *string                             `json:"description,omitempty" xml:"description,omitempty" maxLength:"1000"`
	Targets     []*types.TicketSlaPolicyTargetInput `json:"targets" xml:"targets" required:"true" minItems:"1"`
}

func (c *CreateTicketSlaPolicyRequest) GetName() (value string) {
	if c == nil {
		return
	}
	return c.Name
}

func (c *CreateTicketSlaPolicyRequest) GetDescription() (value *string) {
	if c == nil {
		return
	}
	return c.Description
}

func (c *CreateTicketSlaPolicyRequest) GetTargets() (value []*types.TicketSlaPolicyTargetInput) {
	if c == nil {
		return
	}
	return c.Targets
}

func (c *CreateTicketSlaPolicyRequest) SetName(name string) {
	c.Name = name
}

func (c *CreateTicketSlaPolicyRequest) SetDescription(description *string) {
	c.Description = description
}

func (c *CreateTicketSlaPolicyRequest) SetTargets(targets []*types.TicketSlaPolicyTargetInput) {
	c.Targets = targets
}

func (c *CreateTicketSlaPolicyRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (c CreateTicketSlaPolicyRequest) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: CreateTicketSlaPolicyRequest to string"
	}
	return string(jsonData)
}

func (c *CreateTicketSlaPolicyRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, c)
}

func (c *CreateTicketSlaPolicyRequest) MarshalJSON() ([]byte, error) {
	type embed CreateTicketSlaPolicyRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}

type UpdateTicketSlaPolicyRequest struct {
	PolicyId    string                              `json:"-" url:"-"`
	Name        *string                             `json:"name,omitempty" xml:"name,omitempty" maxLength:"120" minLength:"1"`
	Description *string                             `json:"description,omitempty" xml:"description,omitempty" maxLength:"1000"`
	Targets     []*types.TicketSlaPolicyTargetInput `json:"targets,omitempty" xml:"targets,omitempty" minItems:"1"`
	Archived    *bool                               `json:"archived,omitempty" xml:"archived,omitempty"`
}

func (u *UpdateTicketSlaPolicyRequest) GetPolicyId() (value string) {
	if u == nil {
		return
	}
	return u.PolicyId
}

func (u *UpdateTicketSlaPolicyRequest) GetName() (value *string) {
	if u == nil {
		return
	}
	return u.Name
}

func (u *UpdateTicketSlaPolicyRequest) GetDescription() (value *string) {
	if u == nil {
		return
	}
	return u.Description
}

func (u *UpdateTicketSlaPolicyRequest) GetTargets() (value []*types.TicketSlaPolicyTargetInput) {
	if u == nil {
		return
	}
	return u.Targets
}

func (u *UpdateTicketSlaPolicyRequest) GetArchived() (value *bool) {
	if u == nil {
		return
	}
	return u.Archived
}

func (u *UpdateTicketSlaPolicyRequest) SetPolicyId(policyId string) {
	u.PolicyId = policyId
}

func (u *UpdateTicketSlaPolicyRequest) SetName(name *string) {
	u.Name = name
}

func (u *UpdateTicketSlaPolicyRequest) SetDescription(description *string) {
	u.Description = description
}

func (u *UpdateTicketSlaPolicyRequest) SetTargets(targets []*types.TicketSlaPolicyTargetInput) {
	u.Targets = targets
}

func (u *UpdateTicketSlaPolicyRequest) SetArchived(archived *bool) {
	u.Archived = archived
}

func (u *UpdateTicketSlaPolicyRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (u UpdateTicketSlaPolicyRequest) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateTicketSlaPolicyRequest to string"
	}
	return string(jsonData)
}

func (u *UpdateTicketSlaPolicyRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, u)
}

func (u *UpdateTicketSlaPolicyRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateTicketSlaPolicyRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	return json.Marshal(marshaler)
}

var (
	listSlaPoliciesRequestFieldIncludeArchived = big.NewInt(1 << 0)
	listSlaPoliciesRequestFieldPageSize        = big.NewInt(1 << 1)
	listSlaPoliciesRequestFieldCursor          = big.NewInt(1 << 2)
)

type ListSlaPoliciesRequest struct {
	IncludeArchived *bool   `json:"-" url:"include_archived,omitempty"`
	PageSize        *int    `json:"-" url:"page_size,omitempty"`
	Cursor          *string `json:"-" url:"cursor,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListSlaPoliciesRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetIncludeArchived sets the IncludeArchived field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSlaPoliciesRequest) SetIncludeArchived(includeArchived *bool) {
	l.IncludeArchived = includeArchived
	l.require(listSlaPoliciesRequestFieldIncludeArchived)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSlaPoliciesRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listSlaPoliciesRequestFieldPageSize)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSlaPoliciesRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listSlaPoliciesRequestFieldCursor)
}
