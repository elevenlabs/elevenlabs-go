package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type CreateAgentIssueRequestModel struct {
	// Conversation this agent issue is about.
	ConversationId string `json:"conversation_id" xml:"conversation_id" required:"true"`
	// One-line headline shown in the issues list. Defaults to one derived from the comments, falling back to the conversation's summary title. Ignored when the comment is added to the conversation's open issue.
	Title *string `json:"title,omitempty" xml:"title,omitempty" maxLength:"120" minLength:"1"`
	// The problem this agent issue is about, covering the whole conversation rather than a single turn.
	QaComment *string `json:"qa_comment,omitempty" xml:"qa_comment,omitempty" maxLength:"10000" minLength:"1"`
	// Optional turn-level comments on what went wrong.
	TurnComments []*TurnCommentRequestModel `json:"turn_comments,omitempty" xml:"turn_comments,omitempty" maxItems:"200"`
	// How urgently the agent issue needs attention. If the conversation already has an open issue, it is raised to this priority when lower.
	Priority *AgentIssuePriority `json:"priority,omitempty" xml:"priority,omitempty"`
}

func (c *CreateAgentIssueRequestModel) GetConversationId() (value string) {
	if c == nil {
		return
	}
	return c.ConversationId
}

func (c *CreateAgentIssueRequestModel) GetTitle() (value *string) {
	if c == nil {
		return
	}
	return c.Title
}

func (c *CreateAgentIssueRequestModel) GetQaComment() (value *string) {
	if c == nil {
		return
	}
	return c.QaComment
}

func (c *CreateAgentIssueRequestModel) GetTurnComments() (value []*TurnCommentRequestModel) {
	if c == nil {
		return
	}
	return c.TurnComments
}

func (c *CreateAgentIssueRequestModel) GetPriority() (value *AgentIssuePriority) {
	if c == nil {
		return
	}
	return c.Priority
}

func (c *CreateAgentIssueRequestModel) SetConversationId(conversationId string) {
	c.ConversationId = conversationId
}

func (c *CreateAgentIssueRequestModel) SetTitle(title *string) {
	c.Title = title
}

func (c *CreateAgentIssueRequestModel) SetQaComment(qaComment *string) {
	c.QaComment = qaComment
}

func (c *CreateAgentIssueRequestModel) SetTurnComments(turnComments []*TurnCommentRequestModel) {
	c.TurnComments = turnComments
}

func (c *CreateAgentIssueRequestModel) SetPriority(priority *AgentIssuePriority) {
	c.Priority = priority
}

func (c *CreateAgentIssueRequestModel) GetExtraProperties() map[string]interface{} {
	return nil
}

func (c CreateAgentIssueRequestModel) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: CreateAgentIssueRequestModel to string"
	}
	return string(jsonData)
}

func (c *CreateAgentIssueRequestModel) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, c)
}

func (c *CreateAgentIssueRequestModel) MarshalJSON() ([]byte, error) {
	type embed CreateAgentIssueRequestModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
