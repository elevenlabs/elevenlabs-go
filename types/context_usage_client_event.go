package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ContextUsageClientEvent struct {
	ContextUsageEvent *ContextUsageClientEventData `json:"context_usage_event" xml:"context_usage_event" required:"true"`
	extraProperties   map[string]interface{}
}

func (c *ContextUsageClientEvent) GetContextUsageEvent() (value *ContextUsageClientEventData) {
	if c == nil {
		return
	}
	return c.ContextUsageEvent
}

func (c *ContextUsageClientEvent) SetContextUsageEvent(contextUsageEvent *ContextUsageClientEventData) {
	c.ContextUsageEvent = contextUsageEvent
}

func (c *ContextUsageClientEvent) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c ContextUsageClientEvent) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ContextUsageClientEvent to string"
	}
	return string(jsonData)
}

func (c *ContextUsageClientEvent) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, c); err != nil {
		return err
	}
	type alias ContextUsageClientEvent
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*c = ContextUsageClientEvent(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *c, "type")
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	return nil
}

func (c *ContextUsageClientEvent) MarshalJSON() ([]byte, error) {
	type embed ContextUsageClientEvent
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
