package option

import (
	core "github.com/elevenlabs/elevenlabs-go/core"
	"github.com/elevenlabs/elevenlabs-go/wif"
)

// WithWorkloadIdentity authenticates with workload identity federation instead of an API key. It sets the HTTP
// client, so a later WithHTTPClient replaces it: for a custom client, pass wif.NewHTTPClient(credentials, yours).
func WithWorkloadIdentity(credentials *wif.Credentials) *core.HTTPClientOption {
	return &core.HTTPClientOption{HTTPClient: wif.NewHTTPClient(credentials, nil)}
}
