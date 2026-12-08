package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type ResellerWelcomeCopy struct {
	DetailsTable    []*BookingDetailRow                `json:"details_table,omitempty" xml:"details_table,omitempty"`
	Subject         []*ResellerWelcomeCopySubjectItem  `json:"subject,omitempty" xml:"subject,omitempty"`
	Heading         []*ResellerWelcomeCopyHeadingItem  `json:"heading,omitempty" xml:"heading,omitempty"`
	Greeting        []*ResellerWelcomeCopyGreetingItem `json:"greeting,omitempty" xml:"greeting,omitempty"`
	Intro           []*ResellerWelcomeCopyIntroItem    `json:"intro,omitempty" xml:"intro,omitempty"`
	Body            []*ResellerWelcomeCopyBodyItem     `json:"body,omitempty" xml:"body,omitempty"`
	CtaLabel        []*ResellerWelcomeCopyCtaLabelItem `json:"cta_label,omitempty" xml:"cta_label,omitempty"`
	Closing         []*ResellerWelcomeCopyClosingItem  `json:"closing,omitempty" xml:"closing,omitempty"`
	extraProperties map[string]interface{}
}

func (r *ResellerWelcomeCopy) GetDetailsTable() (value []*BookingDetailRow) {
	if r == nil {
		return
	}
	return r.DetailsTable
}

func (r *ResellerWelcomeCopy) GetSubject() (value []*ResellerWelcomeCopySubjectItem) {
	if r == nil {
		return
	}
	return r.Subject
}

func (r *ResellerWelcomeCopy) GetHeading() (value []*ResellerWelcomeCopyHeadingItem) {
	if r == nil {
		return
	}
	return r.Heading
}

func (r *ResellerWelcomeCopy) GetGreeting() (value []*ResellerWelcomeCopyGreetingItem) {
	if r == nil {
		return
	}
	return r.Greeting
}

func (r *ResellerWelcomeCopy) GetIntro() (value []*ResellerWelcomeCopyIntroItem) {
	if r == nil {
		return
	}
	return r.Intro
}

func (r *ResellerWelcomeCopy) GetBody() (value []*ResellerWelcomeCopyBodyItem) {
	if r == nil {
		return
	}
	return r.Body
}

func (r *ResellerWelcomeCopy) GetCtaLabel() (value []*ResellerWelcomeCopyCtaLabelItem) {
	if r == nil {
		return
	}
	return r.CtaLabel
}

func (r *ResellerWelcomeCopy) GetClosing() (value []*ResellerWelcomeCopyClosingItem) {
	if r == nil {
		return
	}
	return r.Closing
}

func (r *ResellerWelcomeCopy) SetDetailsTable(detailsTable []*BookingDetailRow) {
	r.DetailsTable = detailsTable
}

func (r *ResellerWelcomeCopy) SetSubject(subject []*ResellerWelcomeCopySubjectItem) {
	r.Subject = subject
}

func (r *ResellerWelcomeCopy) SetHeading(heading []*ResellerWelcomeCopyHeadingItem) {
	r.Heading = heading
}

func (r *ResellerWelcomeCopy) SetGreeting(greeting []*ResellerWelcomeCopyGreetingItem) {
	r.Greeting = greeting
}

func (r *ResellerWelcomeCopy) SetIntro(intro []*ResellerWelcomeCopyIntroItem) {
	r.Intro = intro
}

func (r *ResellerWelcomeCopy) SetBody(body []*ResellerWelcomeCopyBodyItem) {
	r.Body = body
}

func (r *ResellerWelcomeCopy) SetCtaLabel(ctaLabel []*ResellerWelcomeCopyCtaLabelItem) {
	r.CtaLabel = ctaLabel
}

func (r *ResellerWelcomeCopy) SetClosing(closing []*ResellerWelcomeCopyClosingItem) {
	r.Closing = closing
}

func (r *ResellerWelcomeCopy) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ResellerWelcomeCopy) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ResellerWelcomeCopy to string"
	}
	return string(jsonData)
}

func (r *ResellerWelcomeCopy) UnmarshalJSON(data []byte) error {
	type unmarshaler ResellerWelcomeCopy
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*r = ResellerWelcomeCopy(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ResellerWelcomeCopy) MarshalJSON() ([]byte, error) {
	type embed ResellerWelcomeCopy
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
