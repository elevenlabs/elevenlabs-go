package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type StateUpdateOutput struct {
	type_        string
	VariableName string         `json:"variable_name" xml:"variable_name" required:"true"`
	Expression   *AstNodeOutput `json:"expression" xml:"expression" required:"true"`
	// When false, the LLM may omit the values this update relies on. The update is then skipped, leaving the existing state untouched.
	Required        bool `json:"required" xml:"required" required:"true"`
	extraProperties map[string]interface{}
}

func (s *StateUpdateOutput) GetVariableName() (value string) {
	if s == nil {
		return
	}
	return s.VariableName
}

func (s *StateUpdateOutput) GetExpression() (value *AstNodeOutput) {
	if s == nil {
		return
	}
	return s.Expression
}

func (s *StateUpdateOutput) GetRequired() (value bool) {
	if s == nil {
		return
	}
	return s.Required
}

func (s *StateUpdateOutput) SetVariableName(variableName string) {
	s.VariableName = variableName
}

func (s *StateUpdateOutput) SetExpression(expression *AstNodeOutput) {
	s.Expression = expression
}

func (s *StateUpdateOutput) SetRequired(required bool) {
	s.Required = required
}

func (s *StateUpdateOutput) Type() string {
	return s.type_
}

func (s *StateUpdateOutput) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s StateUpdateOutput) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: StateUpdateOutput to string"
	}
	return string(jsonData)
}

func (s *StateUpdateOutput) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, s); err != nil {
		return err
	}
	type alias StateUpdateOutput
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*s = StateUpdateOutput(tmp)
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "dynamic_variable" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", s, "dynamic_variable", *literals.Type)
	}
	s.type_ = "dynamic_variable"
	extraProperties, err := internal.ExtractExtraProperties(data, *s, "type")
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	return nil
}

func (s *StateUpdateOutput) MarshalJSON() ([]byte, error) {
	type embed StateUpdateOutput
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*s),
		Type:  "dynamic_variable",
	}
	return json.Marshal(marshaler)
}
