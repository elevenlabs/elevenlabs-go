package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type BulkOperationSummary struct {
	BatchId   string              `json:"batch_id" xml:"batch_id" required:"true"`
	Operation string              `json:"operation" xml:"operation" required:"true"`
	Status    BulkOperationStatus `json:"status" xml:"status" required:"true"`
	// Why the whole batch failed, if it did.
	Error           *BulkOperationError  `json:"error,omitempty" xml:"error,omitempty"`
	Counts          *BulkOperationCounts `json:"counts" xml:"counts" required:"true"`
	CreatedAtUnix   int                  `json:"created_at_unix" xml:"created_at_unix" required:"true"`
	UpdatedAtUnix   int                  `json:"updated_at_unix" xml:"updated_at_unix" required:"true"`
	CompletedAtUnix *int                 `json:"completed_at_unix,omitempty" xml:"completed_at_unix,omitempty"`
	extraProperties map[string]interface{}
}

func (b *BulkOperationSummary) GetBatchId() (value string) {
	if b == nil {
		return
	}
	return b.BatchId
}

func (b *BulkOperationSummary) GetOperation() (value string) {
	if b == nil {
		return
	}
	return b.Operation
}

func (b *BulkOperationSummary) GetStatus() (value BulkOperationStatus) {
	if b == nil {
		return
	}
	return b.Status
}

func (b *BulkOperationSummary) GetError() (value *BulkOperationError) {
	if b == nil {
		return
	}
	return b.Error
}

func (b *BulkOperationSummary) GetCounts() (value *BulkOperationCounts) {
	if b == nil {
		return
	}
	return b.Counts
}

func (b *BulkOperationSummary) GetCreatedAtUnix() (value int) {
	if b == nil {
		return
	}
	return b.CreatedAtUnix
}

func (b *BulkOperationSummary) GetUpdatedAtUnix() (value int) {
	if b == nil {
		return
	}
	return b.UpdatedAtUnix
}

func (b *BulkOperationSummary) GetCompletedAtUnix() (value *int) {
	if b == nil {
		return
	}
	return b.CompletedAtUnix
}

func (b *BulkOperationSummary) SetBatchId(batchId string) {
	b.BatchId = batchId
}

func (b *BulkOperationSummary) SetOperation(operation string) {
	b.Operation = operation
}

func (b *BulkOperationSummary) SetStatus(status BulkOperationStatus) {
	b.Status = status
}

func (b *BulkOperationSummary) SetError(error *BulkOperationError) {
	b.Error = error
}

func (b *BulkOperationSummary) SetCounts(counts *BulkOperationCounts) {
	b.Counts = counts
}

func (b *BulkOperationSummary) SetCreatedAtUnix(createdAtUnix int) {
	b.CreatedAtUnix = createdAtUnix
}

func (b *BulkOperationSummary) SetUpdatedAtUnix(updatedAtUnix int) {
	b.UpdatedAtUnix = updatedAtUnix
}

func (b *BulkOperationSummary) SetCompletedAtUnix(completedAtUnix *int) {
	b.CompletedAtUnix = completedAtUnix
}

func (b *BulkOperationSummary) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b BulkOperationSummary) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BulkOperationSummary to string"
	}
	return string(jsonData)
}

func (b *BulkOperationSummary) UnmarshalJSON(data []byte) error {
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

func (b *BulkOperationSummary) MarshalJSON() ([]byte, error) {
	type embed BulkOperationSummary
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
