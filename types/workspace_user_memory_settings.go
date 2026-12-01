package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// Workspace-wide user memory policy, applied to the memory of every agent in it.
type WorkspaceUserMemorySettings struct {
	// Days to retain a user's memories after their last conversation with an agent that has user memory on. None means the system default (365). A change applies to each user from their next such conversation. Unlimited retention is not expressible. Only a workspace admin can change it.
	RetentionDays   *int `json:"retention_days,omitempty" xml:"retention_days,omitempty" max:"3650"`
	extraProperties map[string]interface{}
}

func (w *WorkspaceUserMemorySettings) GetRetentionDays() (value *int) {
	if w == nil {
		return
	}
	return w.RetentionDays
}

func (w *WorkspaceUserMemorySettings) SetRetentionDays(retentionDays *int) {
	w.RetentionDays = retentionDays
}

func (w *WorkspaceUserMemorySettings) GetExtraProperties() map[string]interface{} {
	if w == nil {
		return nil
	}
	return w.extraProperties
}

func (w WorkspaceUserMemorySettings) String() string {
	jsonData, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return "error converting struct: WorkspaceUserMemorySettings to string"
	}
	return string(jsonData)
}

func (w *WorkspaceUserMemorySettings) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, w); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *w)
	if err != nil {
		return err
	}
	w.extraProperties = extraProperties
	return nil
}

func (w *WorkspaceUserMemorySettings) MarshalJSON() ([]byte, error) {
	type embed WorkspaceUserMemorySettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*w),
	}
	return json.Marshal(marshaler)
}
