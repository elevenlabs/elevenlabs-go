package reception

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	"github.com/elevenlabs/elevenlabs-go/types"
	big "math/big"
)

// Request model for replacing the workspace's pronunciation rules.
type ReceptionSetPronunciationRulesRequest struct {
	// The customer workspace a reseller's API key acts on.
	XiWorkspaceId string `json:"-" url:"-" explode:"false" serializationStyle:"simple" headerParam:"xi-workspace-id" required:"true"`
	// The full list of pronunciation rules; sending it replaces the stored list.
	Rules []*types.ReceptionPronunciationRule `json:"rules" xml:"rules" required:"true" maxItems:"100"`
}

func (r *ReceptionSetPronunciationRulesRequest) GetXiWorkspaceId() (value string) {
	if r == nil {
		return
	}
	return r.XiWorkspaceId
}

func (r *ReceptionSetPronunciationRulesRequest) GetRules() (value []*types.ReceptionPronunciationRule) {
	if r == nil {
		return
	}
	return r.Rules
}

func (r *ReceptionSetPronunciationRulesRequest) SetXiWorkspaceId(xiWorkspaceId string) {
	r.XiWorkspaceId = xiWorkspaceId
}

func (r *ReceptionSetPronunciationRulesRequest) SetRules(rules []*types.ReceptionPronunciationRule) {
	r.Rules = rules
}

func (r *ReceptionSetPronunciationRulesRequest) GetExtraProperties() map[string]interface{} {
	return nil
}

func (r ReceptionSetPronunciationRulesRequest) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionSetPronunciationRulesRequest to string"
	}
	return string(jsonData)
}

func (r *ReceptionSetPronunciationRulesRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ReceptionSetPronunciationRulesRequest
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ReceptionSetPronunciationRulesRequest(tmp)
	return nil
}

func (r *ReceptionSetPronunciationRulesRequest) MarshalJSON() ([]byte, error) {
	type embed ReceptionSetPronunciationRulesRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}

var (
	getPronunciationRulesRequestFieldXiWorkspaceId = big.NewInt(1 << 0)
)

type GetPronunciationRulesRequest struct {
	XiWorkspaceId string `json:"-" url:"xi-workspace-id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetPronunciationRulesRequest) require(field *big.Int) {
	if g.explicitFields == nil {
		g.explicitFields = big.NewInt(0)
	}
	g.explicitFields.Or(g.explicitFields, field)
}

// SetXiWorkspaceId sets the XiWorkspaceId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetPronunciationRulesRequest) SetXiWorkspaceId(xiWorkspaceId string) {
	g.XiWorkspaceId = xiWorkspaceId
	g.require(getPronunciationRulesRequestFieldXiWorkspaceId)
}
