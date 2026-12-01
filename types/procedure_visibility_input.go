package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ProcedureVisibilityInput struct {
	Expression      *AstNodeInput `json:"expression" xml:"expression" required:"true"`
	extraProperties map[string]interface{}
}

func (p *ProcedureVisibilityInput) GetExpression() (value *AstNodeInput) {
	if p == nil {
		return
	}
	return p.Expression
}

func (p *ProcedureVisibilityInput) SetExpression(expression *AstNodeInput) {
	p.Expression = expression
}

func (p *ProcedureVisibilityInput) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p ProcedureVisibilityInput) String() string {
	jsonData, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "error converting struct: ProcedureVisibilityInput to string"
	}
	return string(jsonData)
}

func (p *ProcedureVisibilityInput) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, p); err != nil {
		return err
	}
	type alias ProcedureVisibilityInput
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*p = ProcedureVisibilityInput(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	return nil
}

func (p *ProcedureVisibilityInput) MarshalJSON() ([]byte, error) {
	type embed ProcedureVisibilityInput
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	return json.Marshal(marshaler)
}
