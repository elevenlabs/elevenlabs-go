package agents

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type EraseUserMemoryRequestModel struct {
	// The id of an agent.
	AgentId string `json:"-" url:"-"`
	// ID of the end user whose memory the agent is to erase. Find it from the `user_id` your conversation initiation data sent with Find Agents User By Identity.
	UserId string `json:"user_id" xml:"user_id" required:"true"`
	// True turns the agent's memory off for this user in future conversations, false turns it back on. Left out, the user's current setting is kept.
	OptOut *bool `json:"opt_out,omitempty" xml:"opt_out,omitempty"`
}

func (e *EraseUserMemoryRequestModel) GetAgentId() (value string) {
	if e == nil {
		return
	}
	return e.AgentId
}

func (e *EraseUserMemoryRequestModel) GetUserId() (value string) {
	if e == nil {
		return
	}
	return e.UserId
}

func (e *EraseUserMemoryRequestModel) GetOptOut() (value *bool) {
	if e == nil {
		return
	}
	return e.OptOut
}

func (e *EraseUserMemoryRequestModel) SetAgentId(agentId string) {
	e.AgentId = agentId
}

func (e *EraseUserMemoryRequestModel) SetUserId(userId string) {
	e.UserId = userId
}

func (e *EraseUserMemoryRequestModel) SetOptOut(optOut *bool) {
	e.OptOut = optOut
}

func (e *EraseUserMemoryRequestModel) GetExtraProperties() map[string]interface{} {
	return nil
}

func (e EraseUserMemoryRequestModel) String() string {
	jsonData, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return "error converting struct: EraseUserMemoryRequestModel to string"
	}
	return string(jsonData)
}

func (e *EraseUserMemoryRequestModel) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, e)
}

func (e *EraseUserMemoryRequestModel) MarshalJSON() ([]byte, error) {
	type embed EraseUserMemoryRequestModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	return json.Marshal(marshaler)
}

type ExportUserMemoryRequestModel struct {
	// The id of an agent.
	AgentId string `json:"-" url:"-"`
	// ID of the end user whose memory the agent is to export. Find it from the `user_id` your conversation initiation data sent with Find Agents User By Identity.
	UserId string `json:"user_id" xml:"user_id" required:"true"`
}

func (e *ExportUserMemoryRequestModel) GetAgentId() (value string) {
	if e == nil {
		return
	}
	return e.AgentId
}

func (e *ExportUserMemoryRequestModel) GetUserId() (value string) {
	if e == nil {
		return
	}
	return e.UserId
}

func (e *ExportUserMemoryRequestModel) SetAgentId(agentId string) {
	e.AgentId = agentId
}

func (e *ExportUserMemoryRequestModel) SetUserId(userId string) {
	e.UserId = userId
}

func (e *ExportUserMemoryRequestModel) GetExtraProperties() map[string]interface{} {
	return nil
}

func (e ExportUserMemoryRequestModel) String() string {
	jsonData, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return "error converting struct: ExportUserMemoryRequestModel to string"
	}
	return string(jsonData)
}

func (e *ExportUserMemoryRequestModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, e); err != nil {
		return err
	}
	type alias ExportUserMemoryRequestModel
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*e = ExportUserMemoryRequestModel(tmp)
	return nil
}

func (e *ExportUserMemoryRequestModel) MarshalJSON() ([]byte, error) {
	type embed ExportUserMemoryRequestModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	return json.Marshal(marshaler)
}
