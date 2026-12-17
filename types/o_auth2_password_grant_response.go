package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// Response model for integration-managed OAuth2 password-grant auth connections
type OAuth2PasswordGrantResponse struct {
	Name     string `json:"name" xml:"name" required:"true"`
	Provider string `json:"provider" xml:"provider" required:"true"`
	TokenUrl string `json:"token_url" xml:"token_url" required:"true"`
	Username string `json:"username" xml:"username" required:"true"`
	// The integration credential whose registered app is the OAuth client
	CredentialId string                      `json:"credential_id" xml:"credential_id" required:"true"`
	Scopes       []string                    `json:"scopes,omitempty" xml:"scopes,omitempty"`
	Id           string                      `json:"id" xml:"id" required:"true"`
	UsedBy       *AuthConnectionDependencies `json:"used_by,omitempty" xml:"used_by,omitempty"`
	// Single status field shared by every auth type's stored credential.
	//
	// OAuth values (``REFRESH_FAILED``, ``REVOKED``) are written by the OAuth
	// token-manager refresh path. ``CREDENTIAL_INVALID`` is written by the
	// tool execution path when an upstream response matches a credential's
	// ``failure_signatures`` entry (Bearer, Basic auth, etc.).
	Status          *AuthConnectionStatus `json:"status,omitempty" xml:"status,omitempty"`
	StatusDetail    *string               `json:"status_detail,omitempty" xml:"status_detail,omitempty"`
	StatusUpdatedAt *string               `json:"status_updated_at,omitempty" xml:"status_updated_at,omitempty"`
	extraProperties map[string]interface{}
}

func (o *OAuth2PasswordGrantResponse) GetName() (value string) {
	if o == nil {
		return
	}
	return o.Name
}

func (o *OAuth2PasswordGrantResponse) GetProvider() (value string) {
	if o == nil {
		return
	}
	return o.Provider
}

func (o *OAuth2PasswordGrantResponse) GetTokenUrl() (value string) {
	if o == nil {
		return
	}
	return o.TokenUrl
}

func (o *OAuth2PasswordGrantResponse) GetUsername() (value string) {
	if o == nil {
		return
	}
	return o.Username
}

func (o *OAuth2PasswordGrantResponse) GetCredentialId() (value string) {
	if o == nil {
		return
	}
	return o.CredentialId
}

func (o *OAuth2PasswordGrantResponse) GetScopes() (value []string) {
	if o == nil {
		return
	}
	return o.Scopes
}

func (o *OAuth2PasswordGrantResponse) GetId() (value string) {
	if o == nil {
		return
	}
	return o.Id
}

func (o *OAuth2PasswordGrantResponse) GetUsedBy() (value *AuthConnectionDependencies) {
	if o == nil {
		return
	}
	return o.UsedBy
}

func (o *OAuth2PasswordGrantResponse) GetStatus() (value *AuthConnectionStatus) {
	if o == nil {
		return
	}
	return o.Status
}

func (o *OAuth2PasswordGrantResponse) GetStatusDetail() (value *string) {
	if o == nil {
		return
	}
	return o.StatusDetail
}

func (o *OAuth2PasswordGrantResponse) GetStatusUpdatedAt() (value *string) {
	if o == nil {
		return
	}
	return o.StatusUpdatedAt
}

func (o *OAuth2PasswordGrantResponse) SetName(name string) {
	o.Name = name
}

func (o *OAuth2PasswordGrantResponse) SetProvider(provider string) {
	o.Provider = provider
}

func (o *OAuth2PasswordGrantResponse) SetTokenUrl(tokenUrl string) {
	o.TokenUrl = tokenUrl
}

func (o *OAuth2PasswordGrantResponse) SetUsername(username string) {
	o.Username = username
}

func (o *OAuth2PasswordGrantResponse) SetCredentialId(credentialId string) {
	o.CredentialId = credentialId
}

func (o *OAuth2PasswordGrantResponse) SetScopes(scopes []string) {
	o.Scopes = scopes
}

func (o *OAuth2PasswordGrantResponse) SetId(id string) {
	o.Id = id
}

func (o *OAuth2PasswordGrantResponse) SetUsedBy(usedBy *AuthConnectionDependencies) {
	o.UsedBy = usedBy
}

func (o *OAuth2PasswordGrantResponse) SetStatus(status *AuthConnectionStatus) {
	o.Status = status
}

func (o *OAuth2PasswordGrantResponse) SetStatusDetail(statusDetail *string) {
	o.StatusDetail = statusDetail
}

func (o *OAuth2PasswordGrantResponse) SetStatusUpdatedAt(statusUpdatedAt *string) {
	o.StatusUpdatedAt = statusUpdatedAt
}

func (o *OAuth2PasswordGrantResponse) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o OAuth2PasswordGrantResponse) String() string {
	jsonData, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return "error converting struct: OAuth2PasswordGrantResponse to string"
	}
	return string(jsonData)
}

func (o *OAuth2PasswordGrantResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, o); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *o, "auth_type")
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	return nil
}

func (o *OAuth2PasswordGrantResponse) MarshalJSON() ([]byte, error) {
	type embed OAuth2PasswordGrantResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*o),
	}
	return json.Marshal(marshaler)
}
