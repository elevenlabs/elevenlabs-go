package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// RFC 9964 public AKP JWK for verifying upstream Speech Engine ML-DSA-44 JWTs.
type SpeechEnginePublicJwk struct {
	// Key identifier matching the JWT header `kid`.
	Kid string `json:"kid" xml:"kid" required:"true"`
	// JSON Web Key type (RFC 9964 Algorithm Key Pair).
	Kty *string `json:"kty,omitempty" xml:"kty,omitempty"`
	// JWT signing algorithm (NIST FIPS 204 / RFC 9964).
	Alg *string `json:"alg,omitempty" xml:"alg,omitempty"`
	// Public key use.
	Use *string `json:"use,omitempty" xml:"use,omitempty"`
	// Base64url-encoded 1,312-byte ML-DSA-44 public key (NIST FIPS 204 / RFC 9964).
	Pub             string `json:"pub" xml:"pub" required:"true"`
	extraProperties map[string]interface{}
}

func (s *SpeechEnginePublicJwk) GetKid() (value string) {
	if s == nil {
		return
	}
	return s.Kid
}

func (s *SpeechEnginePublicJwk) GetKty() (value *string) {
	if s == nil {
		return
	}
	return s.Kty
}

func (s *SpeechEnginePublicJwk) GetAlg() (value *string) {
	if s == nil {
		return
	}
	return s.Alg
}

func (s *SpeechEnginePublicJwk) GetUse() (value *string) {
	if s == nil {
		return
	}
	return s.Use
}

func (s *SpeechEnginePublicJwk) GetPub() (value string) {
	if s == nil {
		return
	}
	return s.Pub
}

func (s *SpeechEnginePublicJwk) SetKid(kid string) {
	s.Kid = kid
}

func (s *SpeechEnginePublicJwk) SetKty(kty *string) {
	s.Kty = kty
}

func (s *SpeechEnginePublicJwk) SetAlg(alg *string) {
	s.Alg = alg
}

func (s *SpeechEnginePublicJwk) SetUse(use *string) {
	s.Use = use
}

func (s *SpeechEnginePublicJwk) SetPub(pub string) {
	s.Pub = pub
}

func (s *SpeechEnginePublicJwk) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s SpeechEnginePublicJwk) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: SpeechEnginePublicJwk to string"
	}
	return string(jsonData)
}

func (s *SpeechEnginePublicJwk) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, s); err != nil {
		return err
	}
	type alias SpeechEnginePublicJwk
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*s = SpeechEnginePublicJwk(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	return nil
}

func (s *SpeechEnginePublicJwk) MarshalJSON() ([]byte, error) {
	type embed SpeechEnginePublicJwk
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	return json.Marshal(marshaler)
}
