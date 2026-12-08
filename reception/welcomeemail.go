package reception

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	"github.com/elevenlabs/elevenlabs-go/types"
	big "math/big"
)

type UpdateWelcomeEmailRequestLanguage string

const (
	UpdateWelcomeEmailRequestLanguageEn   UpdateWelcomeEmailRequestLanguage = "en"
	UpdateWelcomeEmailRequestLanguagePtBr UpdateWelcomeEmailRequestLanguage = "pt-br"
)

func NewUpdateWelcomeEmailRequestLanguageFromString(s string) (UpdateWelcomeEmailRequestLanguage, error) {
	switch s {
	case "en":
		return UpdateWelcomeEmailRequestLanguageEn, nil
	case "pt-br":
		return UpdateWelcomeEmailRequestLanguagePtBr, nil
	}
	var t UpdateWelcomeEmailRequestLanguage
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e UpdateWelcomeEmailRequestLanguage) Ptr() *UpdateWelcomeEmailRequestLanguage {
	return &e
}

// A partner's welcome copy; subject, heading and button label cannot be blank.
type ResellerWelcomeCopyRequest struct {
	Language     *UpdateWelcomeEmailRequestLanguage        `json:"-" url:"language,omitempty" explode:"true" serializationStyle:"form" queryParam:"language"`
	DetailsTable []*types.BookingDetailRow                 `json:"details_table,omitempty" xml:"details_table,omitempty" maxItems:"10"`
	Subject      []*ResellerWelcomeCopyRequestSubjectItem  `json:"subject,omitempty" xml:"subject,omitempty" maxItems:"50"`
	Heading      []*ResellerWelcomeCopyRequestHeadingItem  `json:"heading,omitempty" xml:"heading,omitempty" maxItems:"50"`
	Greeting     []*ResellerWelcomeCopyRequestGreetingItem `json:"greeting,omitempty" xml:"greeting,omitempty" maxItems:"50"`
	Intro        []*ResellerWelcomeCopyRequestIntroItem    `json:"intro,omitempty" xml:"intro,omitempty" maxItems:"50"`
	Body         []*ResellerWelcomeCopyRequestBodyItem     `json:"body,omitempty" xml:"body,omitempty" maxItems:"50"`
	CtaLabel     []*ResellerWelcomeCopyRequestCtaLabelItem `json:"cta_label,omitempty" xml:"cta_label,omitempty" maxItems:"50"`
	Closing      []*ResellerWelcomeCopyRequestClosingItem  `json:"closing,omitempty" xml:"closing,omitempty" maxItems:"50"`
}

func (r *ResellerWelcomeCopyRequest) GetLanguage() (value *UpdateWelcomeEmailRequestLanguage) {
	if r == nil {
		return
	}
	return r.Language
}

func (r *ResellerWelcomeCopyRequest) GetDetailsTable() (value []*types.BookingDetailRow) {
	if r == nil {
		return
	}
	return r.DetailsTable
}

func (r *ResellerWelcomeCopyRequest) GetSubject() (value []*ResellerWelcomeCopyRequestSubjectItem) {
	if r == nil {
		return
	}
	return r.Subject
}

func (r *ResellerWelcomeCopyRequest) GetHeading() (value []*ResellerWelcomeCopyRequestHeadingItem) {
	if r == nil {
		return
	}
	return r.Heading
}

func (r *ResellerWelcomeCopyRequest) GetGreeting() (value []*ResellerWelcomeCopyRequestGreetingItem) {
	if r == nil {
		return
	}
	return r.Greeting
}

func (r *ResellerWelcomeCopyRequest) GetIntro() (value []*ResellerWelcomeCopyRequestIntroItem) {
	if r == nil {
		return
	}
	return r.Intro
}

func (r *ResellerWelcomeCopyRequest) GetBody() (value []*ResellerWelcomeCopyRequestBodyItem) {
	if r == nil {
		return
	}
	return r.Body
}

func (r *ResellerWelcomeCopyRequest) GetCtaLabel() (value []*ResellerWelcomeCopyRequestCtaLabelItem) {
	if r == nil {
		return
	}
	return r.CtaLabel
}

func (r *ResellerWelcomeCopyRequest) GetClosing() (value []*ResellerWelcomeCopyRequestClosingItem) {
	if r == nil {
		return
	}
	return r.Closing
}

func (r *ResellerWelcomeCopyRequest) SetLanguage(language *UpdateWelcomeEmailRequestLanguage) {
	r.Language = language
}

func (r *ResellerWelcomeCopyRequest) SetDetailsTable(detailsTable []*types.BookingDetailRow) {
	r.DetailsTable = detailsTable
}

func (r *ResellerWelcomeCopyRequest) SetSubject(subject []*ResellerWelcomeCopyRequestSubjectItem) {
	r.Subject = subject
}

func (r *ResellerWelcomeCopyRequest) SetHeading(heading []*ResellerWelcomeCopyRequestHeadingItem) {
	r.Heading = heading
}

func (r *ResellerWelcomeCopyRequest) SetGreeting(greeting []*ResellerWelcomeCopyRequestGreetingItem) {
	r.Greeting = greeting
}

func (r *ResellerWelcomeCopyRequest) SetIntro(intro []*ResellerWelcomeCopyRequestIntroItem) {
	r.Intro = intro
}

func (r *ResellerWelcomeCopyRequest) SetBody(body []*ResellerWelcomeCopyRequestBodyItem) {
	r.Body = body
}

func (r *ResellerWelcomeCopyRequest) SetCtaLabel(ctaLabel []*ResellerWelcomeCopyRequestCtaLabelItem) {
	r.CtaLabel = ctaLabel
}

func (r *ResellerWelcomeCopyRequest) SetClosing(closing []*ResellerWelcomeCopyRequestClosingItem) {
	r.Closing = closing
}

func (r *ResellerWelcomeCopyRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (r ResellerWelcomeCopyRequest) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerWelcomeCopyRequest to string"
	}
	return string(jsonData)
}

func (r *ResellerWelcomeCopyRequest) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, r)
}

func (r *ResellerWelcomeCopyRequest) MarshalJSON() ([]byte, error) {
	type embed ResellerWelcomeCopyRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}

type ResellerWelcomeCopyRequestSubjectItem struct {
	Type        string
	Placeholder *types.PlaceholderBlock
	Text        *types.TextBlock
}

func (r *ResellerWelcomeCopyRequestSubjectItem) GetPlaceholder() *types.PlaceholderBlock {
	if r == nil {
		return nil
	}
	if r.Placeholder == nil {
		return nil
	}
	return r.Placeholder
}

func (r *ResellerWelcomeCopyRequestSubjectItem) GetText() *types.TextBlock {
	if r == nil {
		return nil
	}
	if r.Text == nil {
		return nil
	}
	return r.Text
}

func (r *ResellerWelcomeCopyRequestSubjectItem) GetType() string {
	if r == nil {
		return ""
	}
	return r.Type
}

func (r *ResellerWelcomeCopyRequestSubjectItem) UnmarshalJSON(data []byte) error {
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
		value := new(types.PlaceholderBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Placeholder = value
	case "text":
		value := new(types.TextBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Text = value
	}
	return nil
}

func (r ResellerWelcomeCopyRequestSubjectItem) MarshalJSON() ([]byte, error) {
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

type ResellerWelcomeCopyRequestSubjectItemVisitor interface {
	VisitPlaceholder(*types.PlaceholderBlock) error
	VisitText(*types.TextBlock) error
}

func (r *ResellerWelcomeCopyRequestSubjectItem) Accept(visitor ResellerWelcomeCopyRequestSubjectItemVisitor) error {
	if r.Placeholder != nil {
		return visitor.VisitPlaceholder(r.Placeholder)
	}
	if r.Text != nil {
		return visitor.VisitText(r.Text)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", r)
}

func (r *ResellerWelcomeCopyRequestSubjectItem) validate() error {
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

type ResellerWelcomeCopyRequestHeadingItem struct {
	Type        string
	Placeholder *types.PlaceholderBlock
	Text        *types.TextBlock
}

func (r *ResellerWelcomeCopyRequestHeadingItem) GetPlaceholder() *types.PlaceholderBlock {
	if r == nil {
		return nil
	}
	if r.Placeholder == nil {
		return nil
	}
	return r.Placeholder
}

func (r *ResellerWelcomeCopyRequestHeadingItem) GetText() *types.TextBlock {
	if r == nil {
		return nil
	}
	if r.Text == nil {
		return nil
	}
	return r.Text
}

func (r *ResellerWelcomeCopyRequestHeadingItem) GetType() string {
	if r == nil {
		return ""
	}
	return r.Type
}

func (r *ResellerWelcomeCopyRequestHeadingItem) UnmarshalJSON(data []byte) error {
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
		value := new(types.PlaceholderBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Placeholder = value
	case "text":
		value := new(types.TextBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Text = value
	}
	return nil
}

func (r ResellerWelcomeCopyRequestHeadingItem) MarshalJSON() ([]byte, error) {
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

type ResellerWelcomeCopyRequestHeadingItemVisitor interface {
	VisitPlaceholder(*types.PlaceholderBlock) error
	VisitText(*types.TextBlock) error
}

func (r *ResellerWelcomeCopyRequestHeadingItem) Accept(visitor ResellerWelcomeCopyRequestHeadingItemVisitor) error {
	if r.Placeholder != nil {
		return visitor.VisitPlaceholder(r.Placeholder)
	}
	if r.Text != nil {
		return visitor.VisitText(r.Text)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", r)
}

func (r *ResellerWelcomeCopyRequestHeadingItem) validate() error {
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

type ResellerWelcomeCopyRequestGreetingItem struct {
	Type        string
	Placeholder *types.PlaceholderBlock
	Text        *types.TextBlock
}

func (r *ResellerWelcomeCopyRequestGreetingItem) GetPlaceholder() *types.PlaceholderBlock {
	if r == nil {
		return nil
	}
	if r.Placeholder == nil {
		return nil
	}
	return r.Placeholder
}

func (r *ResellerWelcomeCopyRequestGreetingItem) GetText() *types.TextBlock {
	if r == nil {
		return nil
	}
	if r.Text == nil {
		return nil
	}
	return r.Text
}

func (r *ResellerWelcomeCopyRequestGreetingItem) GetType() string {
	if r == nil {
		return ""
	}
	return r.Type
}

func (r *ResellerWelcomeCopyRequestGreetingItem) UnmarshalJSON(data []byte) error {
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
		value := new(types.PlaceholderBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Placeholder = value
	case "text":
		value := new(types.TextBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Text = value
	}
	return nil
}

func (r ResellerWelcomeCopyRequestGreetingItem) MarshalJSON() ([]byte, error) {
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

type ResellerWelcomeCopyRequestGreetingItemVisitor interface {
	VisitPlaceholder(*types.PlaceholderBlock) error
	VisitText(*types.TextBlock) error
}

func (r *ResellerWelcomeCopyRequestGreetingItem) Accept(visitor ResellerWelcomeCopyRequestGreetingItemVisitor) error {
	if r.Placeholder != nil {
		return visitor.VisitPlaceholder(r.Placeholder)
	}
	if r.Text != nil {
		return visitor.VisitText(r.Text)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", r)
}

func (r *ResellerWelcomeCopyRequestGreetingItem) validate() error {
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

type ResellerWelcomeCopyRequestIntroItem struct {
	Type        string
	Placeholder *types.PlaceholderBlock
	Text        *types.TextBlock
}

func (r *ResellerWelcomeCopyRequestIntroItem) GetPlaceholder() *types.PlaceholderBlock {
	if r == nil {
		return nil
	}
	if r.Placeholder == nil {
		return nil
	}
	return r.Placeholder
}

func (r *ResellerWelcomeCopyRequestIntroItem) GetText() *types.TextBlock {
	if r == nil {
		return nil
	}
	if r.Text == nil {
		return nil
	}
	return r.Text
}

func (r *ResellerWelcomeCopyRequestIntroItem) GetType() string {
	if r == nil {
		return ""
	}
	return r.Type
}

func (r *ResellerWelcomeCopyRequestIntroItem) UnmarshalJSON(data []byte) error {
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
		value := new(types.PlaceholderBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Placeholder = value
	case "text":
		value := new(types.TextBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Text = value
	}
	return nil
}

func (r ResellerWelcomeCopyRequestIntroItem) MarshalJSON() ([]byte, error) {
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

type ResellerWelcomeCopyRequestIntroItemVisitor interface {
	VisitPlaceholder(*types.PlaceholderBlock) error
	VisitText(*types.TextBlock) error
}

func (r *ResellerWelcomeCopyRequestIntroItem) Accept(visitor ResellerWelcomeCopyRequestIntroItemVisitor) error {
	if r.Placeholder != nil {
		return visitor.VisitPlaceholder(r.Placeholder)
	}
	if r.Text != nil {
		return visitor.VisitText(r.Text)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", r)
}

func (r *ResellerWelcomeCopyRequestIntroItem) validate() error {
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

type ResellerWelcomeCopyRequestBodyItem struct {
	Type        string
	Placeholder *types.PlaceholderBlock
	Text        *types.TextBlock
}

func (r *ResellerWelcomeCopyRequestBodyItem) GetPlaceholder() *types.PlaceholderBlock {
	if r == nil {
		return nil
	}
	if r.Placeholder == nil {
		return nil
	}
	return r.Placeholder
}

func (r *ResellerWelcomeCopyRequestBodyItem) GetText() *types.TextBlock {
	if r == nil {
		return nil
	}
	if r.Text == nil {
		return nil
	}
	return r.Text
}

func (r *ResellerWelcomeCopyRequestBodyItem) GetType() string {
	if r == nil {
		return ""
	}
	return r.Type
}

func (r *ResellerWelcomeCopyRequestBodyItem) UnmarshalJSON(data []byte) error {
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
		value := new(types.PlaceholderBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Placeholder = value
	case "text":
		value := new(types.TextBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Text = value
	}
	return nil
}

func (r ResellerWelcomeCopyRequestBodyItem) MarshalJSON() ([]byte, error) {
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

type ResellerWelcomeCopyRequestBodyItemVisitor interface {
	VisitPlaceholder(*types.PlaceholderBlock) error
	VisitText(*types.TextBlock) error
}

func (r *ResellerWelcomeCopyRequestBodyItem) Accept(visitor ResellerWelcomeCopyRequestBodyItemVisitor) error {
	if r.Placeholder != nil {
		return visitor.VisitPlaceholder(r.Placeholder)
	}
	if r.Text != nil {
		return visitor.VisitText(r.Text)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", r)
}

func (r *ResellerWelcomeCopyRequestBodyItem) validate() error {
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

type ResellerWelcomeCopyRequestCtaLabelItem struct {
	Type        string
	Placeholder *types.PlaceholderBlock
	Text        *types.TextBlock
}

func (r *ResellerWelcomeCopyRequestCtaLabelItem) GetPlaceholder() *types.PlaceholderBlock {
	if r == nil {
		return nil
	}
	if r.Placeholder == nil {
		return nil
	}
	return r.Placeholder
}

func (r *ResellerWelcomeCopyRequestCtaLabelItem) GetText() *types.TextBlock {
	if r == nil {
		return nil
	}
	if r.Text == nil {
		return nil
	}
	return r.Text
}

func (r *ResellerWelcomeCopyRequestCtaLabelItem) GetType() string {
	if r == nil {
		return ""
	}
	return r.Type
}

func (r *ResellerWelcomeCopyRequestCtaLabelItem) UnmarshalJSON(data []byte) error {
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
		value := new(types.PlaceholderBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Placeholder = value
	case "text":
		value := new(types.TextBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Text = value
	}
	return nil
}

func (r ResellerWelcomeCopyRequestCtaLabelItem) MarshalJSON() ([]byte, error) {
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

type ResellerWelcomeCopyRequestCtaLabelItemVisitor interface {
	VisitPlaceholder(*types.PlaceholderBlock) error
	VisitText(*types.TextBlock) error
}

func (r *ResellerWelcomeCopyRequestCtaLabelItem) Accept(visitor ResellerWelcomeCopyRequestCtaLabelItemVisitor) error {
	if r.Placeholder != nil {
		return visitor.VisitPlaceholder(r.Placeholder)
	}
	if r.Text != nil {
		return visitor.VisitText(r.Text)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", r)
}

func (r *ResellerWelcomeCopyRequestCtaLabelItem) validate() error {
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

type ResellerWelcomeCopyRequestClosingItem struct {
	Type        string
	Placeholder *types.PlaceholderBlock
	Text        *types.TextBlock
}

func (r *ResellerWelcomeCopyRequestClosingItem) GetPlaceholder() *types.PlaceholderBlock {
	if r == nil {
		return nil
	}
	if r.Placeholder == nil {
		return nil
	}
	return r.Placeholder
}

func (r *ResellerWelcomeCopyRequestClosingItem) GetText() *types.TextBlock {
	if r == nil {
		return nil
	}
	if r.Text == nil {
		return nil
	}
	return r.Text
}

func (r *ResellerWelcomeCopyRequestClosingItem) GetType() string {
	if r == nil {
		return ""
	}
	return r.Type
}

func (r *ResellerWelcomeCopyRequestClosingItem) UnmarshalJSON(data []byte) error {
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
		value := new(types.PlaceholderBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Placeholder = value
	case "text":
		value := new(types.TextBlock)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		r.Text = value
	}
	return nil
}

func (r ResellerWelcomeCopyRequestClosingItem) MarshalJSON() ([]byte, error) {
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

type ResellerWelcomeCopyRequestClosingItemVisitor interface {
	VisitPlaceholder(*types.PlaceholderBlock) error
	VisitText(*types.TextBlock) error
}

func (r *ResellerWelcomeCopyRequestClosingItem) Accept(visitor ResellerWelcomeCopyRequestClosingItemVisitor) error {
	if r.Placeholder != nil {
		return visitor.VisitPlaceholder(r.Placeholder)
	}
	if r.Text != nil {
		return visitor.VisitText(r.Text)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", r)
}

func (r *ResellerWelcomeCopyRequestClosingItem) validate() error {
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

type GetWelcomeEmailRequestLanguage string

const (
	GetWelcomeEmailRequestLanguageEn   GetWelcomeEmailRequestLanguage = "en"
	GetWelcomeEmailRequestLanguagePtBr GetWelcomeEmailRequestLanguage = "pt-br"
)

func NewGetWelcomeEmailRequestLanguageFromString(s string) (GetWelcomeEmailRequestLanguage, error) {
	switch s {
	case "en":
		return GetWelcomeEmailRequestLanguageEn, nil
	case "pt-br":
		return GetWelcomeEmailRequestLanguagePtBr, nil
	}
	var t GetWelcomeEmailRequestLanguage
	return t, fmt.Errorf("%s is not a valid %T", s, t)
}

func (e GetWelcomeEmailRequestLanguage) Ptr() *GetWelcomeEmailRequestLanguage {
	return &e
}

type ResetWelcomeEmailRequestLanguage string

const (
	ResetWelcomeEmailRequestLanguageEn   ResetWelcomeEmailRequestLanguage = "en"
	ResetWelcomeEmailRequestLanguagePtBr ResetWelcomeEmailRequestLanguage = "pt-br"
)

func NewResetWelcomeEmailRequestLanguageFromString(s string) (ResetWelcomeEmailRequestLanguage, error) {
	switch s {
	case "en":
		return ResetWelcomeEmailRequestLanguageEn, nil
	case "pt-br":
		return ResetWelcomeEmailRequestLanguagePtBr, nil
	}
	var t ResetWelcomeEmailRequestLanguage
	return t, fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ResetWelcomeEmailRequestLanguage) Ptr() *ResetWelcomeEmailRequestLanguage {
	return &e
}

var (
	getWelcomeEmailRequestFieldLanguage = big.NewInt(1 << 0)
)

type GetWelcomeEmailRequest struct {
	Language *GetWelcomeEmailRequestLanguage `json:"-" url:"language,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetWelcomeEmailRequest) require(field *big.Int) {
	if g.explicitFields == nil {
		g.explicitFields = big.NewInt(0)
	}
	g.explicitFields.Or(g.explicitFields, field)
}

// SetLanguage sets the Language field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetWelcomeEmailRequest) SetLanguage(language *GetWelcomeEmailRequestLanguage) {
	g.Language = language
	g.require(getWelcomeEmailRequestFieldLanguage)
}

var (
	resetWelcomeEmailRequestFieldLanguage = big.NewInt(1 << 0)
)

type ResetWelcomeEmailRequest struct {
	Language *ResetWelcomeEmailRequestLanguage `json:"-" url:"language,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (r *ResetWelcomeEmailRequest) require(field *big.Int) {
	if r.explicitFields == nil {
		r.explicitFields = big.NewInt(0)
	}
	r.explicitFields.Or(r.explicitFields, field)
}

// SetLanguage sets the Language field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (r *ResetWelcomeEmailRequest) SetLanguage(language *ResetWelcomeEmailRequestLanguage) {
	r.Language = language
	r.require(resetWelcomeEmailRequestFieldLanguage)
}
