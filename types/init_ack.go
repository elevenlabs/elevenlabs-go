package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type InitAck struct {
	type_ string
	// Authentication scheme the Speech Engine server used to verify the inbound WebSocket upgrade ('ml-dsa-44', 'hs256', or 'none').
	AuthScheme InitAckAuthScheme `json:"auth_scheme" xml:"auth_scheme" required:"true"`
	// Optional name of the SDK or integration hosting the Speech Engine server.
	SdkName *string `json:"sdk_name,omitempty" xml:"sdk_name,omitempty" maxLength:"128"`
	// Optional version of the SDK hosting the Speech Engine server.
	SdkVersion      *string `json:"sdk_version,omitempty" xml:"sdk_version,omitempty" maxLength:"64"`
	extraProperties map[string]interface{}
}

func (i *InitAck) GetAuthScheme() (value InitAckAuthScheme) {
	if i == nil {
		return
	}
	return i.AuthScheme
}

func (i *InitAck) GetSdkName() (value *string) {
	if i == nil {
		return
	}
	return i.SdkName
}

func (i *InitAck) GetSdkVersion() (value *string) {
	if i == nil {
		return
	}
	return i.SdkVersion
}

func (i *InitAck) SetAuthScheme(authScheme InitAckAuthScheme) {
	i.AuthScheme = authScheme
}

func (i *InitAck) SetSdkName(sdkName *string) {
	i.SdkName = sdkName
}

func (i *InitAck) SetSdkVersion(sdkVersion *string) {
	i.SdkVersion = sdkVersion
}

func (i *InitAck) Type() string {
	return i.type_
}

func (i *InitAck) GetExtraProperties() map[string]interface{} {
	if i == nil {
		return nil
	}
	return i.extraProperties
}

func (i InitAck) String() string {
	jsonData, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return "error converting struct: InitAck to string"
	}
	return string(jsonData)
}

func (i *InitAck) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, i); err != nil {
		return err
	}
	type alias InitAck
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*i = InitAck(tmp)
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "init_ack" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", i, "init_ack", *literals.Type)
	}
	i.type_ = "init_ack"
	extraProperties, err := internal.ExtractExtraProperties(data, *i, "type")
	if err != nil {
		return err
	}
	i.extraProperties = extraProperties
	return nil
}

func (i *InitAck) MarshalJSON() ([]byte, error) {
	type embed InitAck
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*i),
		Type:  "init_ack",
	}
	return json.Marshal(marshaler)
}
