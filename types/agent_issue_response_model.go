package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type AgentIssueResponseModel struct {
	IssueId string `json:"issue_id" xml:"issue_id" required:"true"`
	// Deprecated: use `issue_id`.
	AgentqaTicketId string `json:"agentqa_ticket_id" xml:"agentqa_ticket_id" required:"true"`
	WorkspaceId     string `json:"workspace_id" xml:"workspace_id" required:"true"`
	OwnerUserId     string `json:"owner_user_id" xml:"owner_user_id" required:"true"`
	AgentId         string `json:"agent_id" xml:"agent_id" required:"true"`
	NeedsClustering bool   `json:"needs_clustering" xml:"needs_clustering" required:"true"`
	// One-line headline for the agent issue. None only on issues created before titles existed.
	Title *string `json:"title" xml:"title" required:"true"`
	// Always null. Issue types are labels, written as `issue_type:<value>`.
	IssueType         any      `json:"issue_type,omitempty" xml:"issue_type,omitempty"`
	Labels            []string `json:"labels" xml:"labels" required:"true"`
	ConversationIds   []string `json:"conversation_ids" xml:"conversation_ids" required:"true"`
	FirstSeenUnixSecs *int     `json:"first_seen_unix_secs" xml:"first_seen_unix_secs" required:"true"`
	LastSeenUnixSecs  *int     `json:"last_seen_unix_secs" xml:"last_seen_unix_secs" required:"true"`
	QaComment         *string  `json:"qa_comment" xml:"qa_comment" required:"true"`
	// Discussion of how to resolve the agent issue, oldest first.
	Comments []*IssueCommentResponseModel `json:"comments" xml:"comments" required:"true"`
	// Deprecated: use `comments`.
	TicketComments  []*IssueCommentResponseModel        `json:"ticket_comments" xml:"ticket_comments" required:"true"`
	TurnComments    []*TurnCommentResponseModel         `json:"turn_comments" xml:"turn_comments" required:"true"`
	Status          AgentIssueStatus                    `json:"status" xml:"status" required:"true"`
	Priority        *AgentIssuePriority                 `json:"priority" xml:"priority" required:"true"`
	PriorityChanges []*IssuePriorityChangeResponseModel `json:"priority_changes" xml:"priority_changes" required:"true"`
	StatusChanges   []*IssueStatusChangeResponseModel   `json:"status_changes" xml:"status_changes" required:"true"`
	// The agent issue this one was merged into, set while its status is 'merged'.
	MergedIntoIssueId *string `json:"merged_into_issue_id,omitempty" xml:"merged_into_issue_id,omitempty"`
	// Deprecated: use `merged_into_issue_id`.
	MergedIntoTicketId *string          `json:"merged_into_ticket_id,omitempty" xml:"merged_into_ticket_id,omitempty"`
	Source             AgentIssueSource `json:"source" xml:"source" required:"true"`
	AssigneeUserId     *string          `json:"assignee_user_id" xml:"assignee_user_id" required:"true"`
	CreatedAtUnixSecs  int              `json:"created_at_unix_secs" xml:"created_at_unix_secs" required:"true"`
	UpdatedAtUnixSecs  int              `json:"updated_at_unix_secs" xml:"updated_at_unix_secs" required:"true"`
	// Where the list's `search` query matched. Set only on searched lists.
	SearchMatch     *IssueSearchMatchResponseModel `json:"search_match,omitempty" xml:"search_match,omitempty"`
	extraProperties map[string]interface{}
}

func (a *AgentIssueResponseModel) GetIssueId() (value string) {
	if a == nil {
		return
	}
	return a.IssueId
}

func (a *AgentIssueResponseModel) GetAgentqaTicketId() (value string) {
	if a == nil {
		return
	}
	return a.AgentqaTicketId
}

func (a *AgentIssueResponseModel) GetWorkspaceId() (value string) {
	if a == nil {
		return
	}
	return a.WorkspaceId
}

func (a *AgentIssueResponseModel) GetOwnerUserId() (value string) {
	if a == nil {
		return
	}
	return a.OwnerUserId
}

func (a *AgentIssueResponseModel) GetAgentId() (value string) {
	if a == nil {
		return
	}
	return a.AgentId
}

func (a *AgentIssueResponseModel) GetNeedsClustering() (value bool) {
	if a == nil {
		return
	}
	return a.NeedsClustering
}

func (a *AgentIssueResponseModel) GetTitle() (value *string) {
	if a == nil {
		return
	}
	return a.Title
}

func (a *AgentIssueResponseModel) GetIssueType() (value any) {
	if a == nil {
		return
	}
	return a.IssueType
}

func (a *AgentIssueResponseModel) GetLabels() (value []string) {
	if a == nil {
		return
	}
	return a.Labels
}

func (a *AgentIssueResponseModel) GetConversationIds() (value []string) {
	if a == nil {
		return
	}
	return a.ConversationIds
}

func (a *AgentIssueResponseModel) GetFirstSeenUnixSecs() (value *int) {
	if a == nil {
		return
	}
	return a.FirstSeenUnixSecs
}

func (a *AgentIssueResponseModel) GetLastSeenUnixSecs() (value *int) {
	if a == nil {
		return
	}
	return a.LastSeenUnixSecs
}

func (a *AgentIssueResponseModel) GetQaComment() (value *string) {
	if a == nil {
		return
	}
	return a.QaComment
}

func (a *AgentIssueResponseModel) GetComments() (value []*IssueCommentResponseModel) {
	if a == nil {
		return
	}
	return a.Comments
}

func (a *AgentIssueResponseModel) GetTicketComments() (value []*IssueCommentResponseModel) {
	if a == nil {
		return
	}
	return a.TicketComments
}

func (a *AgentIssueResponseModel) GetTurnComments() (value []*TurnCommentResponseModel) {
	if a == nil {
		return
	}
	return a.TurnComments
}

func (a *AgentIssueResponseModel) GetStatus() (value AgentIssueStatus) {
	if a == nil {
		return
	}
	return a.Status
}

func (a *AgentIssueResponseModel) GetPriority() (value *AgentIssuePriority) {
	if a == nil {
		return
	}
	return a.Priority
}

func (a *AgentIssueResponseModel) GetPriorityChanges() (value []*IssuePriorityChangeResponseModel) {
	if a == nil {
		return
	}
	return a.PriorityChanges
}

func (a *AgentIssueResponseModel) GetStatusChanges() (value []*IssueStatusChangeResponseModel) {
	if a == nil {
		return
	}
	return a.StatusChanges
}

func (a *AgentIssueResponseModel) GetMergedIntoIssueId() (value *string) {
	if a == nil {
		return
	}
	return a.MergedIntoIssueId
}

func (a *AgentIssueResponseModel) GetMergedIntoTicketId() (value *string) {
	if a == nil {
		return
	}
	return a.MergedIntoTicketId
}

func (a *AgentIssueResponseModel) GetSource() (value AgentIssueSource) {
	if a == nil {
		return
	}
	return a.Source
}

func (a *AgentIssueResponseModel) GetAssigneeUserId() (value *string) {
	if a == nil {
		return
	}
	return a.AssigneeUserId
}

func (a *AgentIssueResponseModel) GetCreatedAtUnixSecs() (value int) {
	if a == nil {
		return
	}
	return a.CreatedAtUnixSecs
}

func (a *AgentIssueResponseModel) GetUpdatedAtUnixSecs() (value int) {
	if a == nil {
		return
	}
	return a.UpdatedAtUnixSecs
}

func (a *AgentIssueResponseModel) GetSearchMatch() (value *IssueSearchMatchResponseModel) {
	if a == nil {
		return
	}
	return a.SearchMatch
}

func (a *AgentIssueResponseModel) SetIssueId(issueId string) {
	a.IssueId = issueId
}

func (a *AgentIssueResponseModel) SetAgentqaTicketId(agentqaTicketId string) {
	a.AgentqaTicketId = agentqaTicketId
}

func (a *AgentIssueResponseModel) SetWorkspaceId(workspaceId string) {
	a.WorkspaceId = workspaceId
}

func (a *AgentIssueResponseModel) SetOwnerUserId(ownerUserId string) {
	a.OwnerUserId = ownerUserId
}

func (a *AgentIssueResponseModel) SetAgentId(agentId string) {
	a.AgentId = agentId
}

func (a *AgentIssueResponseModel) SetNeedsClustering(needsClustering bool) {
	a.NeedsClustering = needsClustering
}

func (a *AgentIssueResponseModel) SetTitle(title *string) {
	a.Title = title
}

func (a *AgentIssueResponseModel) SetIssueType(issueType any) {
	a.IssueType = issueType
}

func (a *AgentIssueResponseModel) SetLabels(labels []string) {
	a.Labels = labels
}

func (a *AgentIssueResponseModel) SetConversationIds(conversationIds []string) {
	a.ConversationIds = conversationIds
}

func (a *AgentIssueResponseModel) SetFirstSeenUnixSecs(firstSeenUnixSecs *int) {
	a.FirstSeenUnixSecs = firstSeenUnixSecs
}

func (a *AgentIssueResponseModel) SetLastSeenUnixSecs(lastSeenUnixSecs *int) {
	a.LastSeenUnixSecs = lastSeenUnixSecs
}

func (a *AgentIssueResponseModel) SetQaComment(qaComment *string) {
	a.QaComment = qaComment
}

func (a *AgentIssueResponseModel) SetComments(comments []*IssueCommentResponseModel) {
	a.Comments = comments
}

func (a *AgentIssueResponseModel) SetTicketComments(ticketComments []*IssueCommentResponseModel) {
	a.TicketComments = ticketComments
}

func (a *AgentIssueResponseModel) SetTurnComments(turnComments []*TurnCommentResponseModel) {
	a.TurnComments = turnComments
}

func (a *AgentIssueResponseModel) SetStatus(status AgentIssueStatus) {
	a.Status = status
}

func (a *AgentIssueResponseModel) SetPriority(priority *AgentIssuePriority) {
	a.Priority = priority
}

func (a *AgentIssueResponseModel) SetPriorityChanges(priorityChanges []*IssuePriorityChangeResponseModel) {
	a.PriorityChanges = priorityChanges
}

func (a *AgentIssueResponseModel) SetStatusChanges(statusChanges []*IssueStatusChangeResponseModel) {
	a.StatusChanges = statusChanges
}

func (a *AgentIssueResponseModel) SetMergedIntoIssueId(mergedIntoIssueId *string) {
	a.MergedIntoIssueId = mergedIntoIssueId
}

func (a *AgentIssueResponseModel) SetMergedIntoTicketId(mergedIntoTicketId *string) {
	a.MergedIntoTicketId = mergedIntoTicketId
}

func (a *AgentIssueResponseModel) SetSource(source AgentIssueSource) {
	a.Source = source
}

func (a *AgentIssueResponseModel) SetAssigneeUserId(assigneeUserId *string) {
	a.AssigneeUserId = assigneeUserId
}

func (a *AgentIssueResponseModel) SetCreatedAtUnixSecs(createdAtUnixSecs int) {
	a.CreatedAtUnixSecs = createdAtUnixSecs
}

func (a *AgentIssueResponseModel) SetUpdatedAtUnixSecs(updatedAtUnixSecs int) {
	a.UpdatedAtUnixSecs = updatedAtUnixSecs
}

func (a *AgentIssueResponseModel) SetSearchMatch(searchMatch *IssueSearchMatchResponseModel) {
	a.SearchMatch = searchMatch
}

func (a *AgentIssueResponseModel) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a AgentIssueResponseModel) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AgentIssueResponseModel to string"
	}
	return string(jsonData)
}

func (a *AgentIssueResponseModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, a); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	return nil
}

func (a *AgentIssueResponseModel) MarshalJSON() ([]byte, error) {
	type embed AgentIssueResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}
