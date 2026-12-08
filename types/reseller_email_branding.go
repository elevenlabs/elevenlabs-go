package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// Per-reseller email settings. Not on the branding or experience requests: dedicated routes write it.
type ResellerEmailBranding struct {
	BrandColor      *string                        `json:"brand_color,omitempty" xml:"brand_color,omitempty" pattern:"^#[0-9A-Fa-f]{6}$"`
	ButtonTextColor *string                        `json:"button_text_color,omitempty" xml:"button_text_color,omitempty" pattern:"^#[0-9A-Fa-f]{6}$"`
	Language        *ResellerEmailBrandingLanguage `json:"language,omitempty" xml:"language,omitempty"`
	extraProperties map[string]interface{}
}

func (r *ResellerEmailBranding) GetBrandColor() (value *string) {
	if r == nil {
		return
	}
	return r.BrandColor
}

func (r *ResellerEmailBranding) GetButtonTextColor() (value *string) {
	if r == nil {
		return
	}
	return r.ButtonTextColor
}

func (r *ResellerEmailBranding) GetLanguage() (value *ResellerEmailBrandingLanguage) {
	if r == nil {
		return
	}
	return r.Language
}

func (r *ResellerEmailBranding) SetBrandColor(brandColor *string) {
	r.BrandColor = brandColor
}

func (r *ResellerEmailBranding) SetButtonTextColor(buttonTextColor *string) {
	r.ButtonTextColor = buttonTextColor
}

func (r *ResellerEmailBranding) SetLanguage(language *ResellerEmailBrandingLanguage) {
	r.Language = language
}

func (r *ResellerEmailBranding) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerEmailBranding) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerEmailBranding to string"
	}
	return string(jsonData)
}

func (r *ResellerEmailBranding) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, r); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ResellerEmailBranding) MarshalJSON() ([]byte, error) {
	type embed ResellerEmailBranding
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
