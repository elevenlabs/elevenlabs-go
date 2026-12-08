package workspace

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	big "math/big"
)

type UpdateWorkspaceGroupUsageLimitRequestModel struct {
	// The ID of the target group.
	GroupId string `json:"-" url:"-"`
	// Monthly credit usage limit shared by the billing group. Use `unlimited` to remove the limit.
	UsageLimit *UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit `json:"usage_limit" xml:"usage_limit" required:"true"`
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModel) GetGroupId() (value string) {
	if u == nil {
		return
	}
	return u.GroupId
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModel) GetUsageLimit() (value *UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit) {
	if u == nil {
		return
	}
	return u.UsageLimit
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModel) SetGroupId(groupId string) {
	u.GroupId = groupId
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModel) SetUsageLimit(usageLimit *UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit) {
	u.UsageLimit = usageLimit
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModel) GetExtraProperties() map[string]interface{} {
	return nil
}

func (u UpdateWorkspaceGroupUsageLimitRequestModel) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateWorkspaceGroupUsageLimitRequestModel to string"
	}
	return string(jsonData)
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, u); err != nil {
		return err
	}
	type alias UpdateWorkspaceGroupUsageLimitRequestModel
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*u = UpdateWorkspaceGroupUsageLimitRequestModel(tmp)
	return nil
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModel) MarshalJSON() ([]byte, error) {
	type embed UpdateWorkspaceGroupUsageLimitRequestModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	return json.Marshal(marshaler)
}

// Monthly credit usage limit shared by the billing group. Use `unlimited` to remove the limit.
type UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit struct {
	Integer                int
	UnlimitedStringLiteral string
	typ                    string
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit) GetInteger() int {
	if u == nil {
		return 0
	}
	return u.Integer
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit) GetUnlimitedStringLiteral() string {
	if u == nil {
		return ""
	}
	return u.UnlimitedStringLiteral
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit) UnmarshalJSON(data []byte) error {
	var valueInteger int
	if err := json.Unmarshal(data, &valueInteger); err == nil {
		u.typ = "Integer"
		u.Integer = valueInteger
		return nil
	}
	var valueUnlimitedStringLiteral string
	if err := json.Unmarshal(data, &valueUnlimitedStringLiteral); err == nil {
		u.typ = "UnlimitedStringLiteral"
		u.UnlimitedStringLiteral = valueUnlimitedStringLiteral
		if u.UnlimitedStringLiteral != "unlimited" {
			return fmt.Errorf("unexpected value for literal on type %T; expected unlimited got %v", u, u.UnlimitedStringLiteral)
		}
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, u)
}

func (u UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit) MarshalJSON() ([]byte, error) {
	if u.typ == "Integer" || u.Integer != 0 {
		return json.Marshal(u.Integer)
	}
	if u.typ == "UnlimitedStringLiteral" || u.UnlimitedStringLiteral != "" {
		return json.Marshal(u.UnlimitedStringLiteral)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", u)
}

type UpdateWorkspaceGroupUsageLimitRequestModelUsageLimitVisitor interface {
	VisitInteger(int) error
	VisitUnlimitedStringLiteral(string) error
}

func (u *UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit) Accept(visitor UpdateWorkspaceGroupUsageLimitRequestModelUsageLimitVisitor) error {
	if u.typ == "Integer" || u.Integer != 0 {
		return visitor.VisitInteger(u.Integer)
	}
	if u.typ == "UnlimitedStringLiteral" || u.UnlimitedStringLiteral != "" {
		return visitor.VisitUnlimitedStringLiteral(u.UnlimitedStringLiteral)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", u)
}

func NewUpdateWorkspaceGroupUsageLimitRequestModelUsageLimitWithUnlimitedStringLiteral() *UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit {
	return &UpdateWorkspaceGroupUsageLimitRequestModelUsageLimit{typ: "UnlimitedStringLiteral", UnlimitedStringLiteral: "unlimited"}
}

var (
	searchGroupsRequestFieldName = big.NewInt(1 << 0)
)

type SearchGroupsRequest struct {
	Name string `json:"-" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (s *SearchGroupsRequest) require(field *big.Int) {
	if s.explicitFields == nil {
		s.explicitFields = big.NewInt(0)
	}
	s.explicitFields.Or(s.explicitFields, field)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SearchGroupsRequest) SetName(name string) {
	s.Name = name
	s.require(searchGroupsRequestFieldName)
}
