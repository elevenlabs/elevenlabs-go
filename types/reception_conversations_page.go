package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionConversationsPage struct {
	Conversations   []*ReceptionConversation `json:"conversations" xml:"conversations" required:"true"`
	NextCursor      *string                  `json:"next_cursor" xml:"next_cursor" required:"true"`
	HasMore         bool                     `json:"has_more" xml:"has_more" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionConversationsPage) GetConversations() (value []*ReceptionConversation) {
	if r == nil {
		return
	}
	return r.Conversations
}

func (r *ReceptionConversationsPage) GetNextCursor() (value *string) {
	if r == nil {
		return
	}
	return r.NextCursor
}

func (r *ReceptionConversationsPage) GetHasMore() (value bool) {
	if r == nil {
		return
	}
	return r.HasMore
}

func (r *ReceptionConversationsPage) SetConversations(conversations []*ReceptionConversation) {
	r.Conversations = conversations
}

func (r *ReceptionConversationsPage) SetNextCursor(nextCursor *string) {
	r.NextCursor = nextCursor
}

func (r *ReceptionConversationsPage) SetHasMore(hasMore bool) {
	r.HasMore = hasMore
}

func (r *ReceptionConversationsPage) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionConversationsPage) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionConversationsPage to string"
	}
	return string(jsonData)
}

func (r *ReceptionConversationsPage) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, r); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ReceptionConversationsPage) MarshalJSON() ([]byte, error) {
	type embed ReceptionConversationsPage
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
