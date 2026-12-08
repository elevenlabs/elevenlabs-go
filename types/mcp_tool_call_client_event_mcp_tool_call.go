package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type McpToolCallClientEventMcpToolCall struct {
	State            string
	AwaitingApproval *McpToolCallClientEventAwaitingApprovalData
	Failure          *McpToolCallClientEventFailureData
	Loading          *McpToolCallClientEventLoadingData
	Success          *McpToolCallClientEventSuccessData
}

func (m *McpToolCallClientEventMcpToolCall) GetAwaitingApproval() *McpToolCallClientEventAwaitingApprovalData {
	if m == nil {
		return nil
	}
	if m.AwaitingApproval == nil {
		return nil
	}
	return m.AwaitingApproval
}

func (m *McpToolCallClientEventMcpToolCall) GetFailure() *McpToolCallClientEventFailureData {
	if m == nil {
		return nil
	}
	if m.Failure == nil {
		return nil
	}
	return m.Failure
}

func (m *McpToolCallClientEventMcpToolCall) GetLoading() *McpToolCallClientEventLoadingData {
	if m == nil {
		return nil
	}
	if m.Loading == nil {
		return nil
	}
	return m.Loading
}

func (m *McpToolCallClientEventMcpToolCall) GetSuccess() *McpToolCallClientEventSuccessData {
	if m == nil {
		return nil
	}
	if m.Success == nil {
		return nil
	}
	return m.Success
}

func (m *McpToolCallClientEventMcpToolCall) GetState() string {
	if m == nil {
		return ""
	}
	return m.State
}

func (m *McpToolCallClientEventMcpToolCall) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	m.State = unmarshaler.State
	if unmarshaler.State == "" {
		return fmt.Errorf("%T did not include discriminant state", m)
	}
	switch unmarshaler.State {
	case "awaiting_approval":
		value := new(McpToolCallClientEventAwaitingApprovalData)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		m.AwaitingApproval = value
	case "failure":
		value := new(McpToolCallClientEventFailureData)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		m.Failure = value
	case "loading":
		value := new(McpToolCallClientEventLoadingData)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		m.Loading = value
	case "success":
		value := new(McpToolCallClientEventSuccessData)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		m.Success = value
	}
	return nil
}

func (m McpToolCallClientEventMcpToolCall) MarshalJSON() ([]byte, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	if m.AwaitingApproval != nil {
		return internal.MarshalJSONWithDiscriminant(m.AwaitingApproval, "state", "awaiting_approval")
	}
	if m.Failure != nil {
		return internal.MarshalJSONWithDiscriminant(m.Failure, "state", "failure")
	}
	if m.Loading != nil {
		return internal.MarshalJSONWithDiscriminant(m.Loading, "state", "loading")
	}
	if m.Success != nil {
		return internal.MarshalJSONWithDiscriminant(m.Success, "state", "success")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", m)
}

type McpToolCallClientEventMcpToolCallVisitor interface {
	VisitAwaitingApproval(*McpToolCallClientEventAwaitingApprovalData) error
	VisitFailure(*McpToolCallClientEventFailureData) error
	VisitLoading(*McpToolCallClientEventLoadingData) error
	VisitSuccess(*McpToolCallClientEventSuccessData) error
}

func (m *McpToolCallClientEventMcpToolCall) Accept(visitor McpToolCallClientEventMcpToolCallVisitor) error {
	if m.AwaitingApproval != nil {
		return visitor.VisitAwaitingApproval(m.AwaitingApproval)
	}
	if m.Failure != nil {
		return visitor.VisitFailure(m.Failure)
	}
	if m.Loading != nil {
		return visitor.VisitLoading(m.Loading)
	}
	if m.Success != nil {
		return visitor.VisitSuccess(m.Success)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", m)
}

func (m *McpToolCallClientEventMcpToolCall) validate() error {
	if m == nil {
		return fmt.Errorf("type %T is nil", m)
	}
	var fields []string
	if m.AwaitingApproval != nil {
		fields = append(fields, "awaiting_approval")
	}
	if m.Failure != nil {
		fields = append(fields, "failure")
	}
	if m.Loading != nil {
		fields = append(fields, "loading")
	}
	if m.Success != nil {
		fields = append(fields, "success")
	}
	if len(fields) == 0 {
		if m.State != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", m, m.State)
		}
		return fmt.Errorf("type %T is empty", m)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", m, fields)
	}
	if m.State != "" {
		field := fields[0]
		if m.State != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				m,
				m.State,
				m,
			)
		}
	}
	return nil
}
