package customersupport

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	big "math/big"
)

type CreateTicketTagRequest struct {
	Name string `json:"name" xml:"name" required:"true" maxLength:"120" minLength:"1"`
}

func (c *CreateTicketTagRequest) GetName() (value string) {
	if c == nil {
		return
	}
	return c.Name
}

func (c *CreateTicketTagRequest) SetName(name string) {
	c.Name = name
}

func (c *CreateTicketTagRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (c CreateTicketTagRequest) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: CreateTicketTagRequest to string"
	}
	return string(jsonData)
}

func (c *CreateTicketTagRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, c); err != nil {
		return err
	}
	type alias CreateTicketTagRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*c = CreateTicketTagRequest(tmp)
	return nil
}

func (c *CreateTicketTagRequest) MarshalJSON() ([]byte, error) {
	type embed CreateTicketTagRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}

type UpdateTicketTagRequest struct {
	TagId    string  `json:"-" url:"-"`
	Name     *string `json:"name,omitempty" xml:"name,omitempty" maxLength:"120" minLength:"1"`
	Archived *bool   `json:"archived,omitempty" xml:"archived,omitempty"`
}

func (u *UpdateTicketTagRequest) GetTagId() (value string) {
	if u == nil {
		return
	}
	return u.TagId
}

func (u *UpdateTicketTagRequest) GetName() (value *string) {
	if u == nil {
		return
	}
	return u.Name
}

func (u *UpdateTicketTagRequest) GetArchived() (value *bool) {
	if u == nil {
		return
	}
	return u.Archived
}

func (u *UpdateTicketTagRequest) SetTagId(tagId string) {
	u.TagId = tagId
}

func (u *UpdateTicketTagRequest) SetName(name *string) {
	u.Name = name
}

func (u *UpdateTicketTagRequest) SetArchived(archived *bool) {
	u.Archived = archived
}

func (u *UpdateTicketTagRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (u UpdateTicketTagRequest) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateTicketTagRequest to string"
	}
	return string(jsonData)
}

func (u *UpdateTicketTagRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, u)
}

func (u *UpdateTicketTagRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateTicketTagRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	return json.Marshal(marshaler)
}

var (
	listTagsRequestFieldIds             = big.NewInt(1 << 0)
	listTagsRequestFieldIncludeArchived = big.NewInt(1 << 1)
	listTagsRequestFieldPageSize        = big.NewInt(1 << 2)
	listTagsRequestFieldCursor          = big.NewInt(1 << 3)
)

type ListTagsRequest struct {
	Ids             []*string `json:"-" url:"ids,omitempty"`
	IncludeArchived *bool     `json:"-" url:"include_archived,omitempty"`
	PageSize        *int      `json:"-" url:"page_size,omitempty"`
	Cursor          *string   `json:"-" url:"cursor,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListTagsRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetIds sets the Ids field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTagsRequest) SetIds(ids []*string) {
	l.Ids = ids
	l.require(listTagsRequestFieldIds)
}

// SetIncludeArchived sets the IncludeArchived field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTagsRequest) SetIncludeArchived(includeArchived *bool) {
	l.IncludeArchived = includeArchived
	l.require(listTagsRequestFieldIncludeArchived)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTagsRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listTagsRequestFieldPageSize)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTagsRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listTagsRequestFieldCursor)
}
