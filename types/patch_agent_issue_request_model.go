package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type PatchAgentIssueRequestModel struct {
	// If provided, updates the agent issue's title. Omit to leave unchanged.
	Title *string `json:"title,omitempty" xml:"title,omitempty" maxLength:"120" minLength:"1"`
	// If provided, updates the agent issue's description. Omit to leave unchanged.
	QaComment *string `json:"qa_comment,omitempty" xml:"qa_comment,omitempty" maxLength:"10000" minLength:"1"`
	// If provided, updates the agent issue's status. Omit to leave unchanged.
	Status *AgentIssueStatus `json:"status,omitempty" xml:"status,omitempty"`
	// If provided, updates who is responsible for resolving this agent issue. Must be a workspace member with at least viewer access to the agent. Pass null to unassign. Omit to leave unchanged.
	AssigneeUserId *string `json:"assignee_user_id,omitempty" xml:"assignee_user_id,omitempty"`
	// If provided, updates how urgently the agent issue needs attention. Pass null to clear it. Omit to leave unchanged.
	Priority *AgentIssuePriority `json:"priority,omitempty" xml:"priority,omitempty"`
	// If provided, replaces the agent issue's labels with this list. Pass an empty list to remove them all. Omit to leave unchanged. Each label is trimmed and must be 1 to 50 characters; duplicates are dropped.
	Labels []string `json:"labels,omitempty" xml:"labels,omitempty" maxItems:"20"`
}

func (p *PatchAgentIssueRequestModel) GetTitle() (value *string) {
	if p == nil {
		return
	}
	return p.Title
}

func (p *PatchAgentIssueRequestModel) GetQaComment() (value *string) {
	if p == nil {
		return
	}
	return p.QaComment
}

func (p *PatchAgentIssueRequestModel) GetStatus() (value *AgentIssueStatus) {
	if p == nil {
		return
	}
	return p.Status
}

func (p *PatchAgentIssueRequestModel) GetAssigneeUserId() (value *string) {
	if p == nil {
		return
	}
	return p.AssigneeUserId
}

func (p *PatchAgentIssueRequestModel) GetPriority() (value *AgentIssuePriority) {
	if p == nil {
		return
	}
	return p.Priority
}

func (p *PatchAgentIssueRequestModel) GetLabels() (value []string) {
	if p == nil {
		return
	}
	return p.Labels
}

func (p *PatchAgentIssueRequestModel) SetTitle(title *string) {
	p.Title = title
}

func (p *PatchAgentIssueRequestModel) SetQaComment(qaComment *string) {
	p.QaComment = qaComment
}

func (p *PatchAgentIssueRequestModel) SetStatus(status *AgentIssueStatus) {
	p.Status = status
}

func (p *PatchAgentIssueRequestModel) SetAssigneeUserId(assigneeUserId *string) {
	p.AssigneeUserId = assigneeUserId
}

func (p *PatchAgentIssueRequestModel) SetPriority(priority *AgentIssuePriority) {
	p.Priority = priority
}

func (p *PatchAgentIssueRequestModel) SetLabels(labels []string) {
	p.Labels = labels
}

func (p *PatchAgentIssueRequestModel) GetExtraProperties() map[string]interface{} {
	return nil
}

func (p PatchAgentIssueRequestModel) String() string {
	jsonData, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "error converting struct: PatchAgentIssueRequestModel to string"
	}
	return string(jsonData)
}

func (p *PatchAgentIssueRequestModel) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, p)
}

func (p *PatchAgentIssueRequestModel) MarshalJSON() ([]byte, error) {
	type embed PatchAgentIssueRequestModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	return json.Marshal(marshaler)
}
