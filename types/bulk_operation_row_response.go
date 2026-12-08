package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type BulkOperationRowResponse struct {
	Row             int                 `json:"row" xml:"row" required:"true"`
	Status          BulkRowStatus       `json:"status" xml:"status" required:"true"`
	WorkspaceId     *string             `json:"workspace_id,omitempty" xml:"workspace_id,omitempty"`
	Error           *BulkOperationError `json:"error,omitempty" xml:"error,omitempty"`
	Result          map[string]any      `json:"result,omitempty"`
	extraProperties map[string]interface{}
}

func (b *BulkOperationRowResponse) GetRow() (value int) {
	if b == nil {
		return
	}
	return b.Row
}

func (b *BulkOperationRowResponse) GetStatus() (value BulkRowStatus) {
	if b == nil {
		return
	}
	return b.Status
}

func (b *BulkOperationRowResponse) GetWorkspaceId() (value *string) {
	if b == nil {
		return
	}
	return b.WorkspaceId
}

func (b *BulkOperationRowResponse) GetError() (value *BulkOperationError) {
	if b == nil {
		return
	}
	return b.Error
}

func (b *BulkOperationRowResponse) GetResult() (value map[string]any) {
	if b == nil {
		return
	}
	return b.Result
}

func (b *BulkOperationRowResponse) SetRow(row int) {
	b.Row = row
}

func (b *BulkOperationRowResponse) SetStatus(status BulkRowStatus) {
	b.Status = status
}

func (b *BulkOperationRowResponse) SetWorkspaceId(workspaceId *string) {
	b.WorkspaceId = workspaceId
}

func (b *BulkOperationRowResponse) SetError(error *BulkOperationError) {
	b.Error = error
}

func (b *BulkOperationRowResponse) SetResult(result map[string]any) {
	b.Result = result
}

func (b *BulkOperationRowResponse) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b BulkOperationRowResponse) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BulkOperationRowResponse to string"
	}
	return string(jsonData)
}

func (b *BulkOperationRowResponse) UnmarshalJSON(data []byte) error {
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

func (b *BulkOperationRowResponse) MarshalJSON() ([]byte, error) {
	type embed BulkOperationRowResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
