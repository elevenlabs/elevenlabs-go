package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type BulkOperationCounts struct {
	Total           int `json:"total" xml:"total" required:"true"`
	Succeeded       int `json:"succeeded" xml:"succeeded" required:"true"`
	Failed          int `json:"failed" xml:"failed" required:"true"`
	Pending         int `json:"pending" xml:"pending" required:"true"`
	extraProperties map[string]interface{}
}

func (b *BulkOperationCounts) GetTotal() (value int) {
	if b == nil {
		return
	}
	return b.Total
}

func (b *BulkOperationCounts) GetSucceeded() (value int) {
	if b == nil {
		return
	}
	return b.Succeeded
}

func (b *BulkOperationCounts) GetFailed() (value int) {
	if b == nil {
		return
	}
	return b.Failed
}

func (b *BulkOperationCounts) GetPending() (value int) {
	if b == nil {
		return
	}
	return b.Pending
}

func (b *BulkOperationCounts) SetTotal(total int) {
	b.Total = total
}

func (b *BulkOperationCounts) SetSucceeded(succeeded int) {
	b.Succeeded = succeeded
}

func (b *BulkOperationCounts) SetFailed(failed int) {
	b.Failed = failed
}

func (b *BulkOperationCounts) SetPending(pending int) {
	b.Pending = pending
}

func (b *BulkOperationCounts) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b BulkOperationCounts) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BulkOperationCounts to string"
	}
	return string(jsonData)
}

func (b *BulkOperationCounts) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, b); err != nil {
		return err
	}
	type alias BulkOperationCounts
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*b = BulkOperationCounts(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	return nil
}

func (b *BulkOperationCounts) MarshalJSON() ([]byte, error) {
	type embed BulkOperationCounts
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
