package reception

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	big "math/big"
)

type CreateBulkOperationRequest struct {
	// Which bulk operation each row runs.
	Operation string `json:"operation" xml:"operation" required:"true"`
	// Client-generated key for this batch. Submitting the same key and rows again returns the batch already started; the same key with other rows gets 400 `idempotency_key_reused`.
	IdempotencyKey string `json:"idempotency_key" xml:"idempotency_key" required:"true" maxLength:"255" minLength:"1"`
	// Every row is checked before any runs: one invalid row refuses the batch with a 400 listing each row's problem.
	Rows []map[string]any `json:"rows" xml:"rows" required:"true" minItems:"1" maxItems:"250"`
}

func (c *CreateBulkOperationRequest) GetOperation() (value string) {
	if c == nil {
		return
	}
	return c.Operation
}

func (c *CreateBulkOperationRequest) GetIdempotencyKey() (value string) {
	if c == nil {
		return
	}
	return c.IdempotencyKey
}

func (c *CreateBulkOperationRequest) GetRows() (value []map[string]any) {
	if c == nil {
		return
	}
	return c.Rows
}

func (c *CreateBulkOperationRequest) SetOperation(operation string) {
	c.Operation = operation
}

func (c *CreateBulkOperationRequest) SetIdempotencyKey(idempotencyKey string) {
	c.IdempotencyKey = idempotencyKey
}

func (c *CreateBulkOperationRequest) SetRows(rows []map[string]any) {
	c.Rows = rows
}

func (c *CreateBulkOperationRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (c CreateBulkOperationRequest) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: CreateBulkOperationRequest to string"
	}
	return string(jsonData)
}

func (c *CreateBulkOperationRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, c); err != nil {
		return err
	}
	type alias CreateBulkOperationRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*c = CreateBulkOperationRequest(tmp)
	return nil
}

func (c *CreateBulkOperationRequest) MarshalJSON() ([]byte, error) {
	type embed CreateBulkOperationRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}

var (
	listBulkOperationsRequestFieldCursor   = big.NewInt(1 << 0)
	listBulkOperationsRequestFieldPageSize = big.NewInt(1 << 1)
)

type ListBulkOperationsRequest struct {
	Cursor   *string `json:"-" url:"cursor,omitempty"`
	PageSize *int    `json:"-" url:"page_size,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListBulkOperationsRequest) require(field *big.Int) {
	if l.explicitFields == nil {
		l.explicitFields = big.NewInt(0)
	}
	l.explicitFields.Or(l.explicitFields, field)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBulkOperationsRequest) SetCursor(cursor *string) {
	l.Cursor = cursor
	l.require(listBulkOperationsRequestFieldCursor)
}

// SetPageSize sets the PageSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBulkOperationsRequest) SetPageSize(pageSize *int) {
	l.PageSize = pageSize
	l.require(listBulkOperationsRequestFieldPageSize)
}
