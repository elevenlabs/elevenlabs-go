package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ResellerWelcomeEmailResponse struct {
	Copy                *ResellerWelcomeCopy          `json:"copy" xml:"copy" required:"true"`
	IsDefault           bool                          `json:"is_default" xml:"is_default" required:"true"`
	Language            ResellerEmailBrandingLanguage `json:"language" xml:"language" required:"true"`
	AllowedPlaceholders []string                      `json:"allowed_placeholders" xml:"allowed_placeholders" required:"true"`
	// What the dashboard preview needs besides the copy, worked out as the send would.
	Preview         *WelcomeEmailPreview `json:"preview" xml:"preview" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ResellerWelcomeEmailResponse) GetCopy() (value *ResellerWelcomeCopy) {
	if r == nil {
		return
	}
	return r.Copy
}

func (r *ResellerWelcomeEmailResponse) GetIsDefault() (value bool) {
	if r == nil {
		return
	}
	return r.IsDefault
}

func (r *ResellerWelcomeEmailResponse) GetLanguage() (value ResellerEmailBrandingLanguage) {
	if r == nil {
		return
	}
	return r.Language
}

func (r *ResellerWelcomeEmailResponse) GetAllowedPlaceholders() (value []string) {
	if r == nil {
		return
	}
	return r.AllowedPlaceholders
}

func (r *ResellerWelcomeEmailResponse) GetPreview() (value *WelcomeEmailPreview) {
	if r == nil {
		return
	}
	return r.Preview
}

func (r *ResellerWelcomeEmailResponse) SetCopy(copy *ResellerWelcomeCopy) {
	r.Copy = copy
}

func (r *ResellerWelcomeEmailResponse) SetIsDefault(isDefault bool) {
	r.IsDefault = isDefault
}

func (r *ResellerWelcomeEmailResponse) SetLanguage(language ResellerEmailBrandingLanguage) {
	r.Language = language
}

func (r *ResellerWelcomeEmailResponse) SetAllowedPlaceholders(allowedPlaceholders []string) {
	r.AllowedPlaceholders = allowedPlaceholders
}

func (r *ResellerWelcomeEmailResponse) SetPreview(preview *WelcomeEmailPreview) {
	r.Preview = preview
}

func (r *ResellerWelcomeEmailResponse) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerWelcomeEmailResponse) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerWelcomeEmailResponse to string"
	}
	return string(jsonData)
}

func (r *ResellerWelcomeEmailResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ResellerWelcomeEmailResponse
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ResellerWelcomeEmailResponse(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ResellerWelcomeEmailResponse) MarshalJSON() ([]byte, error) {
	type embed ResellerWelcomeEmailResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
