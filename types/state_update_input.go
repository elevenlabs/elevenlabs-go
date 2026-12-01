package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type StateUpdateInput struct {
	Type         *string       `json:"type,omitempty" xml:"type,omitempty"`
	VariableName string        `json:"variable_name" xml:"variable_name" required:"true"`
	Expression   *AstNodeInput `json:"expression" xml:"expression" required:"true"`
	// When false, the LLM may omit the values this update relies on. The update is then skipped, leaving the existing state untouched.
	Required        *bool `json:"required,omitempty" xml:"required,omitempty"`
	extraProperties map[string]interface{}
}

func (s *StateUpdateInput) GetType() (value *string) {
	if s == nil {
		return
	}
	return s.Type
}

func (s *StateUpdateInput) GetVariableName() (value string) {
	if s == nil {
		return
	}
	return s.VariableName
}

func (s *StateUpdateInput) GetExpression() (value *AstNodeInput) {
	if s == nil {
		return
	}
	return s.Expression
}

func (s *StateUpdateInput) GetRequired() (value *bool) {
	if s == nil {
		return
	}
	return s.Required
}

func (s *StateUpdateInput) SetType(type_ *string) {
	s.Type = type_
}

func (s *StateUpdateInput) SetVariableName(variableName string) {
	s.VariableName = variableName
}

func (s *StateUpdateInput) SetExpression(expression *AstNodeInput) {
	s.Expression = expression
}

func (s *StateUpdateInput) SetRequired(required *bool) {
	s.Required = required
}

func (s *StateUpdateInput) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s StateUpdateInput) String() string {
	jsonData, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "error converting struct: StateUpdateInput to string"
	}
	return string(jsonData)
}

func (s *StateUpdateInput) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, s); err != nil {
		return err
	}
	type alias StateUpdateInput
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*s = StateUpdateInput(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	return nil
}

func (s *StateUpdateInput) MarshalJSON() ([]byte, error) {
	type embed StateUpdateInput
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	return json.Marshal(marshaler)
}
