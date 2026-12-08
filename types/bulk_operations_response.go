package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type BulkOperationsResponse struct {
	BulkOperations  []*BulkOperationSummary `json:"bulk_operations" xml:"bulk_operations" required:"true"`
	NextCursor      *string                 `json:"next_cursor,omitempty" xml:"next_cursor,omitempty"`
	HasMore         *bool                   `json:"has_more,omitempty" xml:"has_more,omitempty"`
	extraProperties map[string]interface{}
}

func (b *BulkOperationsResponse) GetBulkOperations() (value []*BulkOperationSummary) {
	if b == nil {
		return
	}
	return b.BulkOperations
}

func (b *BulkOperationsResponse) GetNextCursor() (value *string) {
	if b == nil {
		return
	}
	return b.NextCursor
}

func (b *BulkOperationsResponse) GetHasMore() (value *bool) {
	if b == nil {
		return
	}
	return b.HasMore
}

func (b *BulkOperationsResponse) SetBulkOperations(bulkOperations []*BulkOperationSummary) {
	b.BulkOperations = bulkOperations
}

func (b *BulkOperationsResponse) SetNextCursor(nextCursor *string) {
	b.NextCursor = nextCursor
}

func (b *BulkOperationsResponse) SetHasMore(hasMore *bool) {
	b.HasMore = hasMore
}

func (b *BulkOperationsResponse) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b BulkOperationsResponse) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BulkOperationsResponse to string"
	}
	return string(jsonData)
}

func (b *BulkOperationsResponse) UnmarshalJSON(data []byte) error {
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

func (b *BulkOperationsResponse) MarshalJSON() ([]byte, error) {
	type embed BulkOperationsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
