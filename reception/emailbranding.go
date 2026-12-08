package reception

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// The email branding fields, each checked alone; the PUT merges them over the stored ones.
type ResellerEmailBrandingUpdate struct {
	BrandColor      *string                              `json:"brand_color,omitempty" xml:"brand_color,omitempty" pattern:"^#[0-9A-Fa-f]{6}$"`
	ButtonTextColor *string                              `json:"button_text_color,omitempty" xml:"button_text_color,omitempty" pattern:"^#[0-9A-Fa-f]{6}$"`
	Language        *ResellerEmailBrandingUpdateLanguage `json:"language,omitempty" xml:"language,omitempty"`
}

func (r *ResellerEmailBrandingUpdate) GetBrandColor() (value *string) {
	if r == nil {
		return
	}
	return r.BrandColor
}

func (r *ResellerEmailBrandingUpdate) GetButtonTextColor() (value *string) {
	if r == nil {
		return
	}
	return r.ButtonTextColor
}

func (r *ResellerEmailBrandingUpdate) GetLanguage() (value *ResellerEmailBrandingUpdateLanguage) {
	if r == nil {
		return
	}
	return r.Language
}

func (r *ResellerEmailBrandingUpdate) SetBrandColor(brandColor *string) {
	r.BrandColor = brandColor
}

func (r *ResellerEmailBrandingUpdate) SetButtonTextColor(buttonTextColor *string) {
	r.ButtonTextColor = buttonTextColor
}

func (r *ResellerEmailBrandingUpdate) SetLanguage(language *ResellerEmailBrandingUpdateLanguage) {
	r.Language = language
}

func (r *ResellerEmailBrandingUpdate) GetExtraProperties() map[string]interface{} {
	return nil
}

func (r ResellerEmailBrandingUpdate) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerEmailBrandingUpdate to string"
	}
	return string(jsonData)
}

func (r *ResellerEmailBrandingUpdate) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, r)
}

func (r *ResellerEmailBrandingUpdate) MarshalJSON() ([]byte, error) {
	type embed ResellerEmailBrandingUpdate
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}

type ResellerEmailBrandingUpdateLanguage string

const (
	ResellerEmailBrandingUpdateLanguageEn   ResellerEmailBrandingUpdateLanguage = "en"
	ResellerEmailBrandingUpdateLanguagePtBr ResellerEmailBrandingUpdateLanguage = "pt-br"
)

func NewResellerEmailBrandingUpdateLanguageFromString(s string) (ResellerEmailBrandingUpdateLanguage, error) {
	switch s {
	case "en":
		return ResellerEmailBrandingUpdateLanguageEn, nil
	case "pt-br":
		return ResellerEmailBrandingUpdateLanguagePtBr, nil
	}
	var t ResellerEmailBrandingUpdateLanguage
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ResellerEmailBrandingUpdateLanguage) Ptr() *ResellerEmailBrandingUpdateLanguage {
	return &e
}
