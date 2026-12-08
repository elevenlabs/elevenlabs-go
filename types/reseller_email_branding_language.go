package types

import (
	"fmt"
)

type ResellerEmailBrandingLanguage string

const (
	ResellerEmailBrandingLanguageEn   ResellerEmailBrandingLanguage = "en"
	ResellerEmailBrandingLanguagePtBr ResellerEmailBrandingLanguage = "pt-br"
)

func NewResellerEmailBrandingLanguageFromString(s string) (ResellerEmailBrandingLanguage, error) {
	switch s {
	case "en":
		return ResellerEmailBrandingLanguageEn, nil
	case "pt-br":
		return ResellerEmailBrandingLanguagePtBr, nil
	}
	var t ResellerEmailBrandingLanguage
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e ResellerEmailBrandingLanguage) Ptr() *ResellerEmailBrandingLanguage {
	return &e
}
