package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

// Message spoken by this node. Use `literal` for exact text or `prompt` to have the LLM generate the message from a description.
type WorkflowSayNodeModelOutputMessage struct {
	Type    string
	Literal *SayNodeLiteralMessageInput
	Prompt  *SayNodePromptMessageInput
}

func (workflowSayNodeModelOutputMessage *WorkflowSayNodeModelOutputMessage) GetLiteral() *SayNodeLiteralMessageInput {
	if workflowSayNodeModelOutputMessage == nil {
		return nil
	}
	if workflowSayNodeModelOutputMessage.Literal == nil {
		return nil
	}
	return workflowSayNodeModelOutputMessage.Literal
}

func (workflowSayNodeModelOutputMessage *WorkflowSayNodeModelOutputMessage) GetPrompt() *SayNodePromptMessageInput {
	if workflowSayNodeModelOutputMessage == nil {
		return nil
	}
	if workflowSayNodeModelOutputMessage.Prompt == nil {
		return nil
	}
	return workflowSayNodeModelOutputMessage.Prompt
}

func (workflowSayNodeModelOutputMessage *WorkflowSayNodeModelOutputMessage) GetType() string {
	if workflowSayNodeModelOutputMessage == nil {
		return ""
	}
	return workflowSayNodeModelOutputMessage.Type
}

func (workflowSayNodeModelOutputMessage *WorkflowSayNodeModelOutputMessage) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	workflowSayNodeModelOutputMessage.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", workflowSayNodeModelOutputMessage)
	}
	switch unmarshaler.Type {
	case "literal":
		value := new(SayNodeLiteralMessageInput)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		workflowSayNodeModelOutputMessage.Literal = value
	case "prompt":
		value := new(SayNodePromptMessageInput)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		workflowSayNodeModelOutputMessage.Prompt = value
	}
	return nil
}

func (workflowSayNodeModelOutputMessage WorkflowSayNodeModelOutputMessage) MarshalJSON() ([]byte, error) {
	if err := workflowSayNodeModelOutputMessage.validate(); err != nil {
		return nil, err
	}
	if workflowSayNodeModelOutputMessage.Literal != nil {
		return internal.MarshalJSONWithDiscriminant(workflowSayNodeModelOutputMessage.Literal, "type", "literal")
	}
	if workflowSayNodeModelOutputMessage.Prompt != nil {
		return internal.MarshalJSONWithDiscriminant(workflowSayNodeModelOutputMessage.Prompt, "type", "prompt")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", workflowSayNodeModelOutputMessage)
}

type WorkflowSayNodeModelOutputMessageVisitor interface {
	VisitLiteral(*SayNodeLiteralMessageInput) error
	VisitPrompt(*SayNodePromptMessageInput) error
}

func (workflowSayNodeModelOutputMessage *WorkflowSayNodeModelOutputMessage) Accept(visitor WorkflowSayNodeModelOutputMessageVisitor) error {
	if workflowSayNodeModelOutputMessage.Literal != nil {
		return visitor.VisitLiteral(workflowSayNodeModelOutputMessage.Literal)
	}
	if workflowSayNodeModelOutputMessage.Prompt != nil {
		return visitor.VisitPrompt(workflowSayNodeModelOutputMessage.Prompt)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", workflowSayNodeModelOutputMessage)
}

func (workflowSayNodeModelOutputMessage *WorkflowSayNodeModelOutputMessage) validate() error {
	if workflowSayNodeModelOutputMessage == nil {
		return fmt.Errorf("type %T is nil", workflowSayNodeModelOutputMessage)
	}
	var fields []string
	if workflowSayNodeModelOutputMessage.Literal != nil {
		fields = append(fields, "literal")
	}
	if workflowSayNodeModelOutputMessage.Prompt != nil {
		fields = append(fields, "prompt")
	}
	if len(fields) == 0 {
		if workflowSayNodeModelOutputMessage.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", workflowSayNodeModelOutputMessage, workflowSayNodeModelOutputMessage.Type)
		}
		return fmt.Errorf("type %T is empty", workflowSayNodeModelOutputMessage)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", workflowSayNodeModelOutputMessage, fields)
	}
	if workflowSayNodeModelOutputMessage.Type != "" {
		field := fields[0]
		if workflowSayNodeModelOutputMessage.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				workflowSayNodeModelOutputMessage,
				workflowSayNodeModelOutputMessage.Type,
				workflowSayNodeModelOutputMessage,
			)
		}
	}
	return nil
}
