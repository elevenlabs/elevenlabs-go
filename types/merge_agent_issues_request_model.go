package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type MergeAgentIssuesRequestModel struct {
	// Open issues of the same agent to fold into this one. They are kept with status 'merged', pointing at this issue.
	SourceIssueIds []string `json:"source_issue_ids" xml:"source_issue_ids" required:"true" minItems:"1" maxItems:"50"`
	// Deprecated: use `source_issue_ids`.
	SourceTicketIds []string `json:"source_ticket_ids,omitempty" xml:"source_ticket_ids,omitempty"`
}

func (m *MergeAgentIssuesRequestModel) GetSourceIssueIds() (value []string) {
	if m == nil {
		return
	}
	return m.SourceIssueIds
}

func (m *MergeAgentIssuesRequestModel) GetSourceTicketIds() (value []string) {
	if m == nil {
		return
	}
	return m.SourceTicketIds
}

func (m *MergeAgentIssuesRequestModel) SetSourceIssueIds(sourceIssueIds []string) {
	m.SourceIssueIds = sourceIssueIds
}

func (m *MergeAgentIssuesRequestModel) SetSourceTicketIds(sourceTicketIds []string) {
	m.SourceTicketIds = sourceTicketIds
}

func (m *MergeAgentIssuesRequestModel) GetExtraProperties() map[string]interface{} {
	return nil
}

func (m MergeAgentIssuesRequestModel) String() string {
	jsonData, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "error converting struct: MergeAgentIssuesRequestModel to string"
	}
	return string(jsonData)
}

func (m *MergeAgentIssuesRequestModel) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, m)
}

func (m *MergeAgentIssuesRequestModel) MarshalJSON() ([]byte, error) {
	type embed MergeAgentIssuesRequestModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*m),
	}
	return json.Marshal(marshaler)
}
