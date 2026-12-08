package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// What the dashboard preview needs besides the copy, worked out as the send would.
type WelcomeEmailPreview struct {
	BrandValues     map[string]string `json:"brand_values" required:"true"`
	FromLine        string            `json:"from_line" xml:"from_line" required:"true"`
	ProductName     string            `json:"product_name" xml:"product_name" required:"true"`
	LogoUrl         *string           `json:"logo_url" xml:"logo_url" required:"true"`
	BrandColor      string            `json:"brand_color" xml:"brand_color" required:"true"`
	ButtonTextColor string            `json:"button_text_color" xml:"button_text_color" required:"true"`
	extraProperties map[string]interface{}
}

func (w *WelcomeEmailPreview) GetBrandValues() (value map[string]string) {
	if w == nil {
		return
	}
	return w.BrandValues
}

func (w *WelcomeEmailPreview) GetFromLine() (value string) {
	if w == nil {
		return
	}
	return w.FromLine
}

func (w *WelcomeEmailPreview) GetProductName() (value string) {
	if w == nil {
		return
	}
	return w.ProductName
}

func (w *WelcomeEmailPreview) GetLogoUrl() (value *string) {
	if w == nil {
		return
	}
	return w.LogoUrl
}

func (w *WelcomeEmailPreview) GetBrandColor() (value string) {
	if w == nil {
		return
	}
	return w.BrandColor
}

func (w *WelcomeEmailPreview) GetButtonTextColor() (value string) {
	if w == nil {
		return
	}
	return w.ButtonTextColor
}

func (w *WelcomeEmailPreview) SetBrandValues(brandValues map[string]string) {
	w.BrandValues = brandValues
}

func (w *WelcomeEmailPreview) SetFromLine(fromLine string) {
	w.FromLine = fromLine
}

func (w *WelcomeEmailPreview) SetProductName(productName string) {
	w.ProductName = productName
}

func (w *WelcomeEmailPreview) SetLogoUrl(logoUrl *string) {
	w.LogoUrl = logoUrl
}

func (w *WelcomeEmailPreview) SetBrandColor(brandColor string) {
	w.BrandColor = brandColor
}

func (w *WelcomeEmailPreview) SetButtonTextColor(buttonTextColor string) {
	w.ButtonTextColor = buttonTextColor
}

func (w *WelcomeEmailPreview) GetExtraProperties() map[string]interface{} {
	if w == nil {
		return nil
	}
	return w.extraProperties
}

func (w WelcomeEmailPreview) String() string {
	jsonData, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return "error converting struct: WelcomeEmailPreview to string"
	}
	return string(jsonData)
}

func (w *WelcomeEmailPreview) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, w); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *w)
	if err != nil {
		return err
	}
	w.extraProperties = extraProperties
	return nil
}

func (w *WelcomeEmailPreview) MarshalJSON() ([]byte, error) {
	type embed WelcomeEmailPreview
	var marshaler = struct {
		embed
	}{
		embed: embed(*w),
	}
	return json.Marshal(marshaler)
}
