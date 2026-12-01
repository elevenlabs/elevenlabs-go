package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ProcedureVisibilityOutput struct {
	Expression      *AstNodeOutput `json:"expression" xml:"expression" required:"true"`
	extraProperties map[string]interface{}
}

func (p *ProcedureVisibilityOutput) GetExpression() (value *AstNodeOutput) {
	if p == nil {
		return
	}
	return p.Expression
}

func (p *ProcedureVisibilityOutput) SetExpression(expression *AstNodeOutput) {
	p.Expression = expression
}

func (p *ProcedureVisibilityOutput) GetExtraProperties() map[string]interface{} {
	if p == nil {
		return nil
	}
	return p.extraProperties
}

func (p ProcedureVisibilityOutput) String() string {
	jsonData, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "error converting struct: ProcedureVisibilityOutput to string"
	}
	return string(jsonData)
}

func (p *ProcedureVisibilityOutput) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, p); err != nil {
		return err
	}
	type alias ProcedureVisibilityOutput
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*p = ProcedureVisibilityOutput(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *p)
	if err != nil {
		return err
	}
	p.extraProperties = extraProperties
	return nil
}

func (p *ProcedureVisibilityOutput) MarshalJSON() ([]byte, error) {
	type embed ProcedureVisibilityOutput
	var marshaler = struct {
		embed
	}{
		embed: embed(*p),
	}
	return json.Marshal(marshaler)
}
