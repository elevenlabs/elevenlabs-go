package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type GetAgentIssuesPageResponseModel struct {
	Issues []*AgentIssueResponseModel `json:"issues" xml:"issues" required:"true"`
	// Deprecated: use `issues`.
	AgentConversationTickets []*AgentIssueResponseModel `json:"agent_conversation_tickets" xml:"agent_conversation_tickets" required:"true"`
	NextCursor               *string                    `json:"next_cursor,omitempty" xml:"next_cursor,omitempty"`
	HasMore                  bool                       `json:"has_more" xml:"has_more" required:"true"`
	extraProperties          map[string]interface{}
}

func (g *GetAgentIssuesPageResponseModel) GetIssues() (value []*AgentIssueResponseModel) {
	if g == nil {
		return
	}
	return g.Issues
}

func (g *GetAgentIssuesPageResponseModel) GetAgentConversationTickets() (value []*AgentIssueResponseModel) {
	if g == nil {
		return
	}
	return g.AgentConversationTickets
}

func (g *GetAgentIssuesPageResponseModel) GetNextCursor() (value *string) {
	if g == nil {
		return
	}
	return g.NextCursor
}

func (g *GetAgentIssuesPageResponseModel) GetHasMore() (value bool) {
	if g == nil {
		return
	}
	return g.HasMore
}

func (g *GetAgentIssuesPageResponseModel) SetIssues(issues []*AgentIssueResponseModel) {
	g.Issues = issues
}

func (g *GetAgentIssuesPageResponseModel) SetAgentConversationTickets(agentConversationTickets []*AgentIssueResponseModel) {
	g.AgentConversationTickets = agentConversationTickets
}

func (g *GetAgentIssuesPageResponseModel) SetNextCursor(nextCursor *string) {
	g.NextCursor = nextCursor
}

func (g *GetAgentIssuesPageResponseModel) SetHasMore(hasMore bool) {
	g.HasMore = hasMore
}

func (g *GetAgentIssuesPageResponseModel) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g GetAgentIssuesPageResponseModel) String() string {
	jsonData, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return "error converting struct: GetAgentIssuesPageResponseModel to string"
	}
	return string(jsonData)
}

func (g *GetAgentIssuesPageResponseModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, g); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	return nil
}

func (g *GetAgentIssuesPageResponseModel) MarshalJSON() ([]byte, error) {
	type embed GetAgentIssuesPageResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	return json.Marshal(marshaler)
}
