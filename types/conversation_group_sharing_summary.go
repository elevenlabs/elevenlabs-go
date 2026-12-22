package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// How widely a group is shared, besides its owner and workspace admins (who always have access).
type ConversationGroupSharingSummary struct {
	// Distinct people besides the owner with access, whether shared directly or through a workspace group they belong to.
	PeopleCount int `json:"people_count" xml:"people_count" required:"true"`
	// Whether every workspace member has access to the group.
	SharedWithEveryone *bool `json:"shared_with_everyone,omitempty" xml:"shared_with_everyone,omitempty"`
	// The preset role every workspace member has, when shared with everyone. None for a workspace custom role.
	EveryoneRole    *ConversationGroupSharingSummaryEveryoneRole `json:"everyone_role,omitempty" xml:"everyone_role,omitempty"`
	extraProperties map[string]interface{}
}

func (c *ConversationGroupSharingSummary) GetPeopleCount() (value int) {
	if c == nil {
		return
	}
	return c.PeopleCount
}

func (c *ConversationGroupSharingSummary) GetSharedWithEveryone() (value *bool) {
	if c == nil {
		return
	}
	return c.SharedWithEveryone
}

func (c *ConversationGroupSharingSummary) GetEveryoneRole() (value *ConversationGroupSharingSummaryEveryoneRole) {
	if c == nil {
		return
	}
	return c.EveryoneRole
}

func (c *ConversationGroupSharingSummary) SetPeopleCount(peopleCount int) {
	c.PeopleCount = peopleCount
}

func (c *ConversationGroupSharingSummary) SetSharedWithEveryone(sharedWithEveryone *bool) {
	c.SharedWithEveryone = sharedWithEveryone
}

func (c *ConversationGroupSharingSummary) SetEveryoneRole(everyoneRole *ConversationGroupSharingSummaryEveryoneRole) {
	c.EveryoneRole = everyoneRole
}

func (c *ConversationGroupSharingSummary) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c ConversationGroupSharingSummary) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ConversationGroupSharingSummary to string"
	}
	return string(jsonData)
}

func (c *ConversationGroupSharingSummary) UnmarshalJSON(data []byte) error {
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

func (c *ConversationGroupSharingSummary) MarshalJSON() ([]byte, error) {
	type embed ConversationGroupSharingSummary
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
