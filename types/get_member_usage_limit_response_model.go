package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type GetMemberUsageLimitResponseModel struct {
	// Monthly credit usage limit of the member or service account. Null when no limit is set.
	UsageLimit      *int `json:"usage_limit" xml:"usage_limit" required:"true"`
	extraProperties map[string]interface{}
}

func (g *GetMemberUsageLimitResponseModel) GetUsageLimit() (value *int) {
	if g == nil {
		return
	}
	return g.UsageLimit
}

func (g *GetMemberUsageLimitResponseModel) SetUsageLimit(usageLimit *int) {
	g.UsageLimit = usageLimit
}

func (g *GetMemberUsageLimitResponseModel) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g GetMemberUsageLimitResponseModel) String() string {
	jsonData, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return "error converting struct: GetMemberUsageLimitResponseModel to string"
	}
	return string(jsonData)
}

func (g *GetMemberUsageLimitResponseModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, g); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	return nil
}

func (g *GetMemberUsageLimitResponseModel) MarshalJSON() ([]byte, error) {
	type embed GetMemberUsageLimitResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	return json.Marshal(marshaler)
}
