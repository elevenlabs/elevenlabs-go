package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type BulkOperationError struct {
	Code            string `json:"code" xml:"code" required:"true"`
	Message         string `json:"message" xml:"message" required:"true"`
	extraProperties map[string]interface{}
}

func (b *BulkOperationError) GetCode() (value string) {
	if b == nil {
		return
	}
	return b.Code
}

func (b *BulkOperationError) GetMessage() (value string) {
	if b == nil {
		return
	}
	return b.Message
}

func (b *BulkOperationError) SetCode(code string) {
	b.Code = code
}

func (b *BulkOperationError) SetMessage(message string) {
	b.Message = message
}

func (b *BulkOperationError) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b BulkOperationError) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BulkOperationError to string"
	}
	return string(jsonData)
}

func (b *BulkOperationError) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, b); err != nil {
		return err
	}
	type alias BulkOperationError
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*b = BulkOperationError(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	return nil
}

func (b *BulkOperationError) MarshalJSON() ([]byte, error) {
	type embed BulkOperationError
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
