package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type ResellerWelcomeCopyGreetingItem struct {
	Type        string
	Placeholder *PlaceholderBlock
	Text        *TextBlock
}

func (r *ResellerWelcomeCopyGreetingItem) GetPlaceholder() *PlaceholderBlock {
	if r == nil {
		return nil
	}
	if r.Placeholder == nil {
		return nil
	}
	return r.Placeholder
}

func (r *ResellerWelcomeCopyGreetingItem) GetText() *TextBlock {
	if r == nil {
		return nil
	}
	if r.Text == nil {
		return nil
	}
	return r.Text
}

func (r *ResellerWelcomeCopyGreetingItem) GetType() string {
	if r == nil {
		return ""
	}
	return r.Type
}

func (r *ResellerWelcomeCopyGreetingItem) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	r.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", r)
	}
	switch unmarshaler.Type {
	case "placeholder":
		value := new(PlaceholderBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Placeholder = value
	case "text":
		value := new(TextBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Text = value
	}
	return nil
}

func (r ResellerWelcomeCopyGreetingItem) MarshalJSON() ([]byte, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}
	if r.Placeholder != nil {
		return internal.MarshalJSONWithDiscriminant(r.Placeholder, "type", "placeholder")
	}
	if r.Text != nil {
		return internal.MarshalJSONWithDiscriminant(r.Text, "type", "text")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", r)
}

type ResellerWelcomeCopyGreetingItemVisitor interface {
	VisitPlaceholder(*PlaceholderBlock) error
	VisitText(*TextBlock) error
}

func (r *ResellerWelcomeCopyGreetingItem) Accept(visitor ResellerWelcomeCopyGreetingItemVisitor) error {
	if r.Placeholder != nil {
		return visitor.VisitPlaceholder(r.Placeholder)
	}
	if r.Text != nil {
		return visitor.VisitText(r.Text)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", r)
}

func (r *ResellerWelcomeCopyGreetingItem) validate() error {
	if r == nil {
		return fmt.Errorf("type %T is nil", r)
	}
	var fields []string
	if r.Placeholder != nil {
		fields = append(fields, "placeholder")
	}
	if r.Text != nil {
		fields = append(fields, "text")
	}
	if len(fields) == 0 {
		if r.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", r, r.Type)
		}
		return fmt.Errorf("type %T is empty", r)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", r, fields)
	}
	if r.Type != "" {
		field := fields[0]
		if r.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				r,
				r.Type,
				r,
			)
		}
	}
	return nil
}
