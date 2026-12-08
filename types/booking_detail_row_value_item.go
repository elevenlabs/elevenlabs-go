package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type BookingDetailRowValueItem struct {
	Type        string
	Placeholder *PlaceholderBlock
	Text        *TextBlock
}

func (b *BookingDetailRowValueItem) GetPlaceholder() *PlaceholderBlock {
	if b == nil {
		return nil
	}
	if b.Placeholder == nil {
		return nil
	}
	return b.Placeholder
}

func (b *BookingDetailRowValueItem) GetText() *TextBlock {
	if b == nil {
		return nil
	}
	if b.Text == nil {
		return nil
	}
	return b.Text
}

func (b *BookingDetailRowValueItem) GetType() string {
	if b == nil {
		return ""
	}
	return b.Type
}

func (b *BookingDetailRowValueItem) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	b.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", b)
	}
	switch unmarshaler.Type {
	case "placeholder":
		value := new(PlaceholderBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		b.Placeholder = value
	case "text":
		value := new(TextBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		b.Text = value
	}
	return nil
}

func (b BookingDetailRowValueItem) MarshalJSON() ([]byte, error) {
	if err := b.validate(); err != nil {
		return nil, err
	}
	if b.Placeholder != nil {
		return internal.MarshalJSONWithDiscriminant(b.Placeholder, "type", "placeholder")
	}
	if b.Text != nil {
		return internal.MarshalJSONWithDiscriminant(b.Text, "type", "text")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", b)
}

type BookingDetailRowValueItemVisitor interface {
	VisitPlaceholder(*PlaceholderBlock) error
	VisitText(*TextBlock) error
}

func (b *BookingDetailRowValueItem) Accept(visitor BookingDetailRowValueItemVisitor) error {
	if b.Placeholder != nil {
		return visitor.VisitPlaceholder(b.Placeholder)
	}
	if b.Text != nil {
		return visitor.VisitText(b.Text)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", b)
}

func (b *BookingDetailRowValueItem) validate() error {
	if b == nil {
		return fmt.Errorf("type %T is nil", b)
	}
	var fields []string
	if b.Placeholder != nil {
		fields = append(fields, "placeholder")
	}
	if b.Text != nil {
		fields = append(fields, "text")
	}
	if len(fields) == 0 {
		if b.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", b, b.Type)
		}
		return fmt.Errorf("type %T is empty", b)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", b, fields)
	}
	if b.Type != "" {
		field := fields[0]
		if b.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				b,
				b.Type,
				b,
			)
		}
	}
	return nil
}
