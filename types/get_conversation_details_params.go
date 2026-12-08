package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type GetConversationDetailsParams struct {
	extraProperties map[string]interface{}
}

func (g *GetConversationDetailsParams) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g GetConversationDetailsParams) String() string {
	jsonData, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return "error converting struct: GetConversationDetailsParams to string"
	}
	return string(jsonData)
}

func (g *GetConversationDetailsParams) UnmarshalJSON(data []byte) error {
	type unmarshaler GetConversationDetailsParams
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetConversationDetailsParams(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g, "smb_tool_type")
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	return nil
}

func (g *GetConversationDetailsParams) MarshalJSON() ([]byte, error) {
	type embed GetConversationDetailsParams
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	return json.Marshal(marshaler)
}
