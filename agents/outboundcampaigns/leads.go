package outboundcampaigns

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	types "github.com/elevenlabs/elevenlabs-go/types"
	big "math/big"
)

type AddLeadsRequest struct {
	CampaignId string `json:"-" url:"-"`
	// Who to add. A recipient whose `id` the campaign already has is skipped, so retrying a request with ids is safe. Recipients without an `id` are always added.
	Recipients []*types.SubmitCampaignRecipient `json:"recipients" xml:"recipients" required:"true" minItems:"1" maxItems:"10000"`
}

func (a *AddLeadsRequest) GetCampaignId() (value string) {
	if a == nil {
		return
	}
	return a.CampaignId
}

func (a *AddLeadsRequest) GetRecipients() (value []*types.SubmitCampaignRecipient) {
	if a == nil {
		return
	}
	return a.Recipients
}

func (a *AddLeadsRequest) SetCampaignId(campaignId string) {
	a.CampaignId = campaignId
}

func (a *AddLeadsRequest) SetRecipients(recipients []*types.SubmitCampaignRecipient) {
	a.Recipients = recipients
}

func (a *AddLeadsRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (a AddLeadsRequest) String() string {
	jsonData, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "error converting struct: AddLeadsRequest to string"
	}
	return string(jsonData)
}

func (a *AddLeadsRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, a); err != nil {
		return err
	}
	type alias AddLeadsRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*a = AddLeadsRequest(tmp)
	return nil
}

func (a *AddLeadsRequest) MarshalJSON() ([]byte, error) {
	type embed AddLeadsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	return json.Marshal(marshaler)
}

type ListLeadsRequestStatus string

const (
	ListLeadsRequestStatusInProgress ListLeadsRequestStatus = "in_progress"
	ListLeadsRequestStatusFinished   ListLeadsRequestStatus = "finished"
)

func NewListLeadsRequestStatusFromString(s string) (ListLeadsRequestStatus, error) {
	switch s {
	case "in_progress":
		return ListLeadsRequestStatusInProgress, nil
	case "finished":
		return ListLeadsRequestStatusFinished, nil
	}
	var t ListLeadsRequestStatus
	return t, fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ListLeadsRequestStatus) Ptr() *ListLeadsRequestStatus {
	return &e
}

var (
	listLeadsRequestFieldPageSize    = big.NewInt(1 << 0)
	listLeadsRequestFieldSearch      = big.NewInt(1 << 1)
	listLeadsRequestFieldStatus      = big.NewInt(1 << 2)
	listLeadsRequestFieldDisposition = big.NewInt(1 << 3)
	listLeadsRequestFieldCursor      = big.NewInt(1 << 4)
)

type ListLeadsRequest struct {
	PageSize    *int                         `json:"-" url:"page_size,omitempty"`
	Search      *string                      `json:"-" url:"search,omitempty"`
	Status      *ListLeadsRequestStatus      `json:"-" url:"status,omitempty"`
	Disposition []*types.TerminalDisposition `json:"-" url:"disposition,omitempty"`
	Cursor      *string                      `json:"-" url:"cursor,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListLeadsRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLeadsRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listLeadsRequestFieldPageSize)
}

// SetSearch sets the Search field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLeadsRequest) SetSearch(search *string) {
	l.Search = search
	l.require(listLeadsRequestFieldSearch)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLeadsRequest) SetStatus(status *ListLeadsRequestStatus) {
	l.Status = status
	l.require(listLeadsRequestFieldStatus)
}

// SetDisposition sets the Disposition field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLeadsRequest) SetDisposition(disposition []*types.TerminalDisposition) {
	l.Disposition = disposition
	l.require(listLeadsRequestFieldDisposition)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLeadsRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listLeadsRequestFieldCursor)
}
