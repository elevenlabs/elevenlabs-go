package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ContextUsageClientEventData struct {
	EventId int `json:"event_id" xml:"event_id" required:"true"`
	// Identifier of the LLM whose context window is reported.
	Model string `json:"model" xml:"model" required:"true"`
	// Prompt size of the turn's last LLM generation in provider tokens (uncached input plus cache reads and writes).
	ContextTokens int `json:"context_tokens" xml:"context_tokens" required:"true"`
	// The model's maximum context window size in tokens.
	ContextLimitTokens int `json:"context_limit_tokens" xml:"context_limit_tokens" required:"true"`
	extraProperties    map[string]interface{}
}

func (c *ContextUsageClientEventData) GetEventId() (value int) {
	if c == nil {
		return
	}
	return c.EventId
}

func (c *ContextUsageClientEventData) GetModel() (value string) {
	if c == nil {
		return
	}
	return c.Model
}

func (c *ContextUsageClientEventData) GetContextTokens() (value int) {
	if c == nil {
		return
	}
	return c.ContextTokens
}

func (c *ContextUsageClientEventData) GetContextLimitTokens() (value int) {
	if c == nil {
		return
	}
	return c.ContextLimitTokens
}

func (c *ContextUsageClientEventData) SetEventId(eventId int) {
	c.EventId = eventId
}

func (c *ContextUsageClientEventData) SetModel(model string) {
	c.Model = model
}

func (c *ContextUsageClientEventData) SetContextTokens(contextTokens int) {
	c.ContextTokens = contextTokens
}

func (c *ContextUsageClientEventData) SetContextLimitTokens(contextLimitTokens int) {
	c.ContextLimitTokens = contextLimitTokens
}

func (c *ContextUsageClientEventData) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c ContextUsageClientEventData) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ContextUsageClientEventData to string"
	}
	return string(jsonData)
}

func (c *ContextUsageClientEventData) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, c); err != nil {
		return err
	}
	type alias ContextUsageClientEventData
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*c = ContextUsageClientEventData(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	return nil
}

func (c *ContextUsageClientEventData) MarshalJSON() ([]byte, error) {
	type embed ContextUsageClientEventData
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
