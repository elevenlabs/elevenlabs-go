package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ConversationGroupResponseModel struct {
	Id          string              `json:"id" xml:"id" required:"true"`
	Title       string              `json:"title" xml:"title" required:"true"`
	Description *string             `json:"description" xml:"description" required:"true"`
	AccessInfo  *ResourceAccessInfo `json:"access_info" xml:"access_info" required:"true"`
	// How widely a group is shared, besides its owner and workspace admins (who always have access).
	Sharing           *ConversationGroupSharingSummary `json:"sharing" xml:"sharing" required:"true"`
	CreatedAtUnixSecs int                              `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	extraProperties   map[string]interface{}
}

func (c *ConversationGroupResponseModel) GetId() (value string) {
	if c == nil {
		return
	}
	return c.Id
}

func (c *ConversationGroupResponseModel) GetTitle() (value string) {
	if c == nil {
		return
	}
	return c.Title
}

func (c *ConversationGroupResponseModel) GetDescription() (value *string) {
	if c == nil {
		return
	}
	return c.Description
}

func (c *ConversationGroupResponseModel) GetAccessInfo() (value *ResourceAccessInfo) {
	if c == nil {
		return
	}
	return c.AccessInfo
}

func (c *ConversationGroupResponseModel) GetSharing() (value *ConversationGroupSharingSummary) {
	if c == nil {
		return
	}
	return c.Sharing
}

func (c *ConversationGroupResponseModel) GetCreatedAtUnixSecs() (value int) {
	if c == nil {
		return
	}
	return c.CreatedAtUnixSecs
}

func (c *ConversationGroupResponseModel) SetId(id string) {
	c.Id = id
}

func (c *ConversationGroupResponseModel) SetTitle(title string) {
	c.Title = title
}

func (c *ConversationGroupResponseModel) SetDescription(description *string) {
	c.Description = description
}

func (c *ConversationGroupResponseModel) SetAccessInfo(accessInfo *ResourceAccessInfo) {
	c.AccessInfo = accessInfo
}

func (c *ConversationGroupResponseModel) SetSharing(sharing *ConversationGroupSharingSummary) {
	c.Sharing = sharing
}

func (c *ConversationGroupResponseModel) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	c.CreatedAtUnixSecs = createdAtUnixSecs
}

func (c *ConversationGroupResponseModel) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c ConversationGroupResponseModel) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ConversationGroupResponseModel to string"
	}
	return string(jsonData)
}

func (c *ConversationGroupResponseModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, c); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	return nil
}

func (c *ConversationGroupResponseModel) MarshalJSON() ([]byte, error) {
	type embed ConversationGroupResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
