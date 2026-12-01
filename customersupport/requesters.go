package customersupport

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	big "math/big"
)

type SyncSlackRequestersRequest struct {
	IntegrationConnectionId string `json:"integration_connection_id" xml:"integration_connection_id" required:"true" minLength:"1"`
}

func (s *SyncSlackRequestersRequest) GetIntegrationConnectionId() (value string) {
	if s == nil {
		return
	}
	return s.IntegrationConnectionId
}

func (s *SyncSlackRequestersRequest) SetIntegrationConnectionId(integrationConnectionId string) {
	s.IntegrationConnectionId = integrationConnectionId
}

func (s *SyncSlackRequestersRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (s SyncSlackRequestersRequest) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SyncSlackRequestersRequest to string"
	}
	return string(jsonData)
}

func (s *SyncSlackRequestersRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, s); err != nil {
		return err
	}
	type alias SyncSlackRequestersRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*s = SyncSlackRequestersRequest(tmp)
	return nil
}

func (s *SyncSlackRequestersRequest) MarshalJSON() ([]byte, error) {
	type embed SyncSlackRequestersRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	return json.Marshal(marshaler)
}

var (
	listRequestersRequestFieldIds      = big.NewInt(1 << 0)
	listRequestersRequestFieldPageSize = big.NewInt(1 << 1)
	listRequestersRequestFieldCursor   = big.NewInt(1 << 2)
)

type ListRequestersRequest struct {
	Ids      []*string `json:"-" url:"ids,omitempty"`
	PageSize *int      `json:"-" url:"page_size,omitempty"`
	Cursor   *string   `json:"-" url:"cursor,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListRequestersRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetIds sets the Ids field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRequestersRequest) SetIds(ids []*string) {
	l.Ids = ids
	l.require(listRequestersRequestFieldIds)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRequestersRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listRequestersRequestFieldPageSize)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRequestersRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listRequestersRequestFieldCursor)
}
