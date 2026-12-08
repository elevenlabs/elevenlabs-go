package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type OpenAiFunctionTool struct {
	Name        string         `json:"name" xml:"name" required:"true"`
	Description *string        `json:"description,omitempty" xml:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
	// ElevenLabs extension: seconds to wait for this function's output before the call times out. Between 1 and 120, or -1 to wait indefinitely. Defaults to 20.
	ResponseTimeoutSecs *int `json:"response_timeout_secs,omitempty" xml:"response_timeout_secs,omitempty"`
	extraProperties     map[string]interface{}
}

func (o *OpenAiFunctionTool) GetName() (value string) {
	if o == nil {
		return
	}
	return o.Name
}

func (o *OpenAiFunctionTool) GetDescription() (value *string) {
	if o == nil {
		return
	}
	return o.Description
}

func (o *OpenAiFunctionTool) GetParameters() (value map[string]any) {
	if o == nil {
		return
	}
	return o.Parameters
}

func (o *OpenAiFunctionTool) GetResponseTimeoutSecs() (value *int) {
	if o == nil {
		return
	}
	return o.ResponseTimeoutSecs
}

func (o *OpenAiFunctionTool) SetName(name string) {
	o.Name = name
}

func (o *OpenAiFunctionTool) SetDescription(description *string) {
	o.Description = description
}

func (o *OpenAiFunctionTool) SetParameters(parameters map[string]any) {
	o.Parameters = parameters
}

func (o *OpenAiFunctionTool) SetResponseTimeoutSecs(responseTimeoutSecs *int) {
	o.ResponseTimeoutSecs = responseTimeoutSecs
}

func (o *OpenAiFunctionTool) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o OpenAiFunctionTool) String() string {
	jsonData, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return "error converting struct: OpenAiFunctionTool to string"
	}
	return string(jsonData)
}

func (o *OpenAiFunctionTool) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, o); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *o, "type")
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	return nil
}

func (o *OpenAiFunctionTool) MarshalJSON() ([]byte, error) {
	type embed OpenAiFunctionTool
	var marshaler = struct {
		embed
	}{
		embed: embed(*o),
	}
	return json.Marshal(marshaler)
}
