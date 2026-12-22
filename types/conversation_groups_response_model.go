package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ConversationGroupsResponseModel struct {
	ConversationGroups []*ConversationGroupResponseModel `json:"conversation_groups" xml:"conversation_groups" required:"true"`
	// Cursor to pass to the next request to fetch the following page.
	NextCursor *string `json:"next_cursor,omitempty" xml:"next_cursor,omitempty"`
	// Whether more conversation groups are available beyond this page.
	HasMore         *bool `json:"has_more,omitempty" xml:"has_more,omitempty"`
	extraProperties map[string]interface{}
}

func (c *ConversationGroupsResponseModel) GetConversationGroups() (value []*ConversationGroupResponseModel) {
	if c == nil {
		return
	}
	return c.ConversationGroups
}

func (c *ConversationGroupsResponseModel) GetNextCursor() (value *string) {
	if c == nil {
		return
	}
	return c.NextCursor
}

func (c *ConversationGroupsResponseModel) GetHasMore() (value *bool) {
	if c == nil {
		return
	}
	return c.HasMore
}

func (c *ConversationGroupsResponseModel) SetConversationGroups(conversationGroups []*ConversationGroupResponseModel) {
	c.ConversationGroups = conversationGroups
}

func (c *ConversationGroupsResponseModel) SetNextCursor(nextCursor *string) {
	c.NextCursor = nextCursor
}

func (c *ConversationGroupsResponseModel) SetHasMore(hasMore *bool) {
	c.HasMore = hasMore
}

func (c *ConversationGroupsResponseModel) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c ConversationGroupsResponseModel) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ConversationGroupsResponseModel to string"
	}
	return string(jsonData)
}

func (c *ConversationGroupsResponseModel) UnmarshalJSON(data []byte) error {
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

func (c *ConversationGroupsResponseModel) MarshalJSON() ([]byte, error) {
	type embed ConversationGroupsResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
