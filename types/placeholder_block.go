package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type PlaceholderBlock struct {
	Key             string `json:"key" xml:"key" required:"true"`
	extraProperties map[string]interface{}
}

func (p *PlaceholderBlock) GetKey() (value string) {
	if p == nil {
		return
	}
	return p.Key
}

func (p *PlaceholderBlock) SetKey(key string) {
	p.Key = key
}

func (p *PlaceholderBlock) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p PlaceholderBlock) String() string {
	jsonData, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "error converting struct: PlaceholderBlock to string"
	}
	return string(jsonData)
}

func (p *PlaceholderBlock) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, p); err != nil {
		return err
	}
	type alias PlaceholderBlock
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*p = PlaceholderBlock(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *p, "type")
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	return nil
}

func (p *PlaceholderBlock) MarshalJSON() ([]byte, error) {
	type embed PlaceholderBlock
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	return json.Marshal(marshaler)
}
