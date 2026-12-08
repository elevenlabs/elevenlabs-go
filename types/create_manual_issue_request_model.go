package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type CreateManualIssueRequestModel struct {
	// One-line headline shown in the issues list. Defaults to one derived from qa_comment.
	Title *string `json:"title,omitempty" xml:"title,omitempty" maxLength:"120" minLength:"1"`
	// What the agent issue is about, e.g. a follow-up task for the agent.
	QaComment string `json:"qa_comment" xml:"qa_comment" required:"true" maxLength:"10000" minLength:"1"`
	// How urgently the agent issue needs attention.
	Priority *AgentIssuePriority `json:"priority,omitempty" xml:"priority,omitempty"`
}

func (c *CreateManualIssueRequestModel) GetTitle() (value *string) {
	if c == nil {
		return
	}
	return c.Title
}

func (c *CreateManualIssueRequestModel) GetQaComment() (value string) {
	if c == nil {
		return
	}
	return c.QaComment
}

func (c *CreateManualIssueRequestModel) GetPriority() (value *AgentIssuePriority) {
	if c == nil {
		return
	}
	return c.Priority
}

func (c *CreateManualIssueRequestModel) SetTitle(title *string) {
	c.Title = title
}

func (c *CreateManualIssueRequestModel) SetQaComment(qaComment string) {
	c.QaComment = qaComment
}

func (c *CreateManualIssueRequestModel) SetPriority(priority *AgentIssuePriority) {
	c.Priority = priority
}

func (c *CreateManualIssueRequestModel) GetExtraProperties() map[string]interface{} {
	return nil
}

func (c CreateManualIssueRequestModel) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: CreateManualIssueRequestModel to string"
	}
	return string(jsonData)
}

func (c *CreateManualIssueRequestModel) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, c)
}

func (c *CreateManualIssueRequestModel) MarshalJSON() ([]byte, error) {
	type embed CreateManualIssueRequestModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
