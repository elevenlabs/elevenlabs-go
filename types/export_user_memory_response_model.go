package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ExportUserMemoryResponseModel struct {
	// ID of the agent whose memory was exported.
	AgentId string `json:"agent_id" xml:"agent_id" required:"true"`
	// ID of the end user the export is about.
	UserId string `json:"user_id" xml:"user_id" required:"true"`
	// When the export was taken.
	ExportedAtUnixSecs int `json:"exported_at_unix_secs" xml:"exported_at_unix_secs" required:"true"`
	// Everything the agent remembers about the user, by who or what it is about, the user first. Includes what is no longer believed.
	Entities        []*RenderedUserMemoryEntity `json:"entities" xml:"entities" required:"true"`
	extraProperties map[string]interface{}
}

func (e *ExportUserMemoryResponseModel) GetAgentId() (value string) {
	if e == nil {
		return
	}
	return e.AgentId
}

func (e *ExportUserMemoryResponseModel) GetUserId() (value string) {
	if e == nil {
		return
	}
	return e.UserId
}

func (e *ExportUserMemoryResponseModel) GetExportedAtUnixSecs() (value int) {
	if e == nil {
		return
	}
	return e.ExportedAtUnixSecs
}

func (e *ExportUserMemoryResponseModel) GetEntities() (value []*RenderedUserMemoryEntity) {
	if e == nil {
		return
	}
	return e.Entities
}

func (e *ExportUserMemoryResponseModel) SetAgentId(agentId string) {
	e.AgentId = agentId
}

func (e *ExportUserMemoryResponseModel) SetUserId(userId string) {
	e.UserId = userId
}

func (e *ExportUserMemoryResponseModel) SetExportedAtUnixSecs(exportedAtUnixSecs int) {
	e.ExportedAtUnixSecs = exportedAtUnixSecs
}

func (e *ExportUserMemoryResponseModel) SetEntities(entities []*RenderedUserMemoryEntity) {
	e.Entities = entities
}

func (e *ExportUserMemoryResponseModel) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e ExportUserMemoryResponseModel) String() string {
	jsonData, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return "error converting struct: ExportUserMemoryResponseModel to string"
	}
	return string(jsonData)
}

func (e *ExportUserMemoryResponseModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, e); err != nil {
		return err
	}
	type alias ExportUserMemoryResponseModel
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*e = ExportUserMemoryResponseModel(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	return nil
}

func (e *ExportUserMemoryResponseModel) MarshalJSON() ([]byte, error) {
	type embed ExportUserMemoryResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	return json.Marshal(marshaler)
}
