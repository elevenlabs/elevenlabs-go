package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// Public verification metadata for authenticating inbound Speech Engine connections from ElevenLabs.
type SpeechEngineUpstreamAuthConfig struct {
	// Expected JWT `iss` claim for `X-ElevenLabs-Speech-Engine-Signature` tokens minted by this stack for the workspace.
	Issuer *string `json:"issuer,omitempty" xml:"issuer,omitempty"`
	// Active ML-DSA-44 public JWKs (RFC 9964 `kty: AKP`) used to verify the ML-DSA-44 JWT carried in the `X-ElevenLabs-Speech-Engine-Signature` header on inbound Speech Engine WebSocket connections.
	Keys            []*SpeechEnginePublicJwk `json:"keys,omitempty" xml:"keys,omitempty"`
	extraProperties map[string]interface{}
}

func (s *SpeechEngineUpstreamAuthConfig) GetIssuer() (value *string) {
	if s == nil {
		return
	}
	return s.Issuer
}

func (s *SpeechEngineUpstreamAuthConfig) GetKeys() (value []*SpeechEnginePublicJwk) {
	if s == nil {
		return
	}
	return s.Keys
}

func (s *SpeechEngineUpstreamAuthConfig) SetIssuer(issuer *string) {
	s.Issuer = issuer
}

func (s *SpeechEngineUpstreamAuthConfig) SetKeys(keys []*SpeechEnginePublicJwk) {
	s.Keys = keys
}

func (s *SpeechEngineUpstreamAuthConfig) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s SpeechEngineUpstreamAuthConfig) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SpeechEngineUpstreamAuthConfig to string"
	}
	return string(jsonData)
}

func (s *SpeechEngineUpstreamAuthConfig) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, s); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	return nil
}

func (s *SpeechEngineUpstreamAuthConfig) MarshalJSON() ([]byte, error) {
	type embed SpeechEngineUpstreamAuthConfig
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	return json.Marshal(marshaler)
}
