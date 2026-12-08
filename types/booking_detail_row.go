package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

// A row in the booking details table (label + value, both block lists).
type BookingDetailRow struct {
	Label           []*BookingDetailRowLabelItem `json:"label,omitempty" xml:"label,omitempty"`
	Value           []*BookingDetailRowValueItem `json:"value,omitempty" xml:"value,omitempty"`
	extraProperties map[string]interface{}
}

func (b *BookingDetailRow) GetLabel() (value []*BookingDetailRowLabelItem) {
	if b == nil {
		return
	}
	return b.Label
}

func (b *BookingDetailRow) GetValue() (value []*BookingDetailRowValueItem) {
	if b == nil {
		return
	}
	return b.Value
}

func (b *BookingDetailRow) SetLabel(label []*BookingDetailRowLabelItem) {
	b.Label = label
}

func (b *BookingDetailRow) SetValue(value []*BookingDetailRowValueItem) {
	b.Value = value
}

func (b *BookingDetailRow) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b BookingDetailRow) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BookingDetailRow to string"
	}
	return string(jsonData)
}

func (b *BookingDetailRow) UnmarshalJSON(data []byte) error {
	type unmarshaler BookingDetailRow
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*b = BookingDetailRow(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	return nil
}

func (b *BookingDetailRow) MarshalJSON() ([]byte, error) {
	type embed BookingDetailRow
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
