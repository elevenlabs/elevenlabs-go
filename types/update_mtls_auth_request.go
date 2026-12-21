package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type UpdateMtlsAuthRequest struct {
	AuthType          *string `json:"auth_type,omitempty" xml:"auth_type,omitempty"`
	Provider          *string `json:"provider,omitempty" xml:"provider,omitempty"`
	ClientCertificate *string `json:"client_certificate,omitempty" xml:"client_certificate,omitempty"`
	ClientKey         *string `json:"client_key,omitempty" xml:"client_key,omitempty"`
	CaCertificate     *string `json:"ca_certificate,omitempty" xml:"ca_certificate,omitempty"`
	KeyPassphrase     *string `json:"key_passphrase,omitempty" xml:"key_passphrase,omitempty"`
	extraProperties   map[string]interface{}
}

func (u *UpdateMtlsAuthRequest) GetAuthType() (value *string) {
	if u == nil {
		return
	}
	return u.AuthType
}

func (u *UpdateMtlsAuthRequest) GetProvider() (value *string) {
	if u == nil {
		return
	}
	return u.Provider
}

func (u *UpdateMtlsAuthRequest) GetClientCertificate() (value *string) {
	if u == nil {
		return
	}
	return u.ClientCertificate
}

func (u *UpdateMtlsAuthRequest) GetClientKey() (value *string) {
	if u == nil {
		return
	}
	return u.ClientKey
}

func (u *UpdateMtlsAuthRequest) GetCaCertificate() (value *string) {
	if u == nil {
		return
	}
	return u.CaCertificate
}

func (u *UpdateMtlsAuthRequest) GetKeyPassphrase() (value *string) {
	if u == nil {
		return
	}
	return u.KeyPassphrase
}

func (u *UpdateMtlsAuthRequest) SetAuthType(authType *string) {
	u.AuthType = authType
}

func (u *UpdateMtlsAuthRequest) SetProvider(provider *string) {
	u.Provider = provider
}

func (u *UpdateMtlsAuthRequest) SetClientCertificate(clientCertificate *string) {
	u.ClientCertificate = clientCertificate
}

func (u *UpdateMtlsAuthRequest) SetClientKey(clientKey *string) {
	u.ClientKey = clientKey
}

func (u *UpdateMtlsAuthRequest) SetCaCertificate(caCertificate *string) {
	u.CaCertificate = caCertificate
}

func (u *UpdateMtlsAuthRequest) SetKeyPassphrase(keyPassphrase *string) {
	u.KeyPassphrase = keyPassphrase
}

func (u *UpdateMtlsAuthRequest) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u UpdateMtlsAuthRequest) String() string {
	jsonData, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return "error converting struct: UpdateMtlsAuthRequest to string"
	}
	return string(jsonData)
}

func (u *UpdateMtlsAuthRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, u); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	return nil
}

func (u *UpdateMtlsAuthRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateMtlsAuthRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	return json.Marshal(marshaler)
}
