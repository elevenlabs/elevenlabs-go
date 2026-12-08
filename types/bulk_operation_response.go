package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type BulkOperationResponse struct {
	BatchId   string              `json:"batch_id" xml:"batch_id" required:"true"`
	Operation string              `json:"operation" xml:"operation" required:"true"`
	Status    BulkOperationStatus `json:"status" xml:"status" required:"true"`
	// Why the whole batch failed, if it did.
	Error           *BulkOperationError         `json:"error,omitempty" xml:"error,omitempty"`
	Counts          *BulkOperationCounts        `json:"counts" xml:"counts" required:"true"`
	CreatedAtUnix   int                         `json:"created_at_unix" xml:"created_at_unix" required:"true"`
	UpdatedAtUnix   int                         `json:"updated_at_unix" xml:"updated_at_unix" required:"true"`
	CompletedAtUnix *int                        `json:"completed_at_unix,omitempty" xml:"completed_at_unix,omitempty"`
	Rows            []*BulkOperationRowResponse `json:"rows" xml:"rows" required:"true"`
	extraProperties map[string]interface{}
}

func (b *BulkOperationResponse) GetBatchId() (value string) {
	if b == nil {
		return
	}
	return b.BatchId
}

func (b *BulkOperationResponse) GetOperation() (value string) {
	if b == nil {
		return
	}
	return b.Operation
}

func (b *BulkOperationResponse) GetStatus() (value BulkOperationStatus) {
	if b == nil {
		return
	}
	return b.Status
}

func (b *BulkOperationResponse) GetError() (value *BulkOperationError) {
	if b == nil {
		return
	}
	return b.Error
}

func (b *BulkOperationResponse) GetCounts() (value *BulkOperationCounts) {
	if b == nil {
		return
	}
	return b.Counts
}

func (b *BulkOperationResponse) GetCreatedAtUnix() (value int) {
	if b == nil {
		return
	}
	return b.CreatedAtUnix
}

func (b *BulkOperationResponse) GetUpdatedAtUnix() (value int) {
	if b == nil {
		return
	}
	return b.UpdatedAtUnix
}

func (b *BulkOperationResponse) GetCompletedAtUnix() (value *int) {
	if b == nil {
		return
	}
	return b.CompletedAtUnix
}

func (b *BulkOperationResponse) GetRows() (value []*BulkOperationRowResponse) {
	if b == nil {
		return
	}
	return b.Rows
}

func (b *BulkOperationResponse) SetBatchId(batchId string) {
	b.BatchId = batchId
}

func (b *BulkOperationResponse) SetOperation(operation string) {
	b.Operation = operation
}

func (b *BulkOperationResponse) SetStatus(status BulkOperationStatus) {
	b.Status = status
}

func (b *BulkOperationResponse) SetError(error *BulkOperationError) {
	b.Error = error
}

func (b *BulkOperationResponse) SetCounts(counts *BulkOperationCounts) {
	b.Counts = counts
}

func (b *BulkOperationResponse) SetCreatedAtUnix(createdAtUnix int) {
	b.CreatedAtUnix = createdAtUnix
}

func (b *BulkOperationResponse) SetUpdatedAtUnix(updatedAtUnix int) {
	b.UpdatedAtUnix = updatedAtUnix
}

func (b *BulkOperationResponse) SetCompletedAtUnix(completedAtUnix *int) {
	b.CompletedAtUnix = completedAtUnix
}

func (b *BulkOperationResponse) SetRows(rows []*BulkOperationRowResponse) {
	b.Rows = rows
}

func (b *BulkOperationResponse) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b BulkOperationResponse) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BulkOperationResponse to string"
	}
	return string(jsonData)
}

func (b *BulkOperationResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, b); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	return nil
}

func (b *BulkOperationResponse) MarshalJSON() ([]byte, error) {
	type embed BulkOperationResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
