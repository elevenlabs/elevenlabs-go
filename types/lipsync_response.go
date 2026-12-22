package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	"time"
)

type LipsyncResponse struct {
	// Unique identifier of the lipsync job.
	LipsyncId string `json:"lipsync_id" xml:"lipsync_id" required:"true"`
	// `preparing` while the media is fetched and prepared, `queued` while it waits for a lipsync worker, `processing` while it is lipsynced, `completed` once the lipsynced video is ready, `rejected` when the source can't be lipsynced (too long, no audio, unreadable), or `failed`.
	Status LipsyncResponseStatus `json:"status" xml:"status" required:"true"`
	// Identifier of the lipsync model used for the job.
	ModelId string `json:"model_id" xml:"model_id" required:"true"`
	// The `reference` passed at creation, echoed verbatim.
	Reference *string `json:"reference,omitempty" xml:"reference,omitempty"`
	// Duration of the source video, in seconds; `null` until the video has been processed.
	DurationS *float64 `json:"duration_s,omitempty" xml:"duration_s,omitempty"`
	// Signed output URLs; `null` unless `status` is `completed`.
	Outputs *LipsyncOutputs `json:"outputs,omitempty" xml:"outputs,omitempty"`
	// Why the job failed; `null` unless `status` is `failed` or `rejected`.
	Error *DubbingErrorResponse `json:"error,omitempty" xml:"error,omitempty"`
	// When the job was created.
	CreatedAt time.Time `json:"created_at" xml:"created_at" required:"true"`
	// When the job completed or failed; `null` while it is in progress.
	CompletedAt *time.Time `json:"completed_at,omitempty" xml:"completed_at,omitempty"`
	// When the job and its output are scheduled for deletion; from then on the job can no longer be fetched. `null` while it is in progress.
	ExpiresAt       *time.Time `json:"expires_at,omitempty" xml:"expires_at,omitempty"`
	extraProperties map[string]interface{}
}

func (l *LipsyncResponse) GetLipsyncId() (value string) {
	if l == nil {
		return
	}
	return l.LipsyncId
}

func (l *LipsyncResponse) GetStatus() (value LipsyncResponseStatus) {
	if l == nil {
		return
	}
	return l.Status
}

func (l *LipsyncResponse) GetModelId() (value string) {
	if l == nil {
		return
	}
	return l.ModelId
}

func (l *LipsyncResponse) GetReference() (value *string) {
	if l == nil {
		return
	}
	return l.Reference
}

func (l *LipsyncResponse) GetDurationS() (value *float64) {
	if l == nil {
		return
	}
	return l.DurationS
}

func (l *LipsyncResponse) GetOutputs() (value *LipsyncOutputs) {
	if l == nil {
		return
	}
	return l.Outputs
}

func (l *LipsyncResponse) GetError() (value *DubbingErrorResponse) {
	if l == nil {
		return
	}
	return l.Error
}

func (l *LipsyncResponse) GetCreatedAt() (value time.Time) {
	if l == nil {
		return
	}
	return l.CreatedAt
}

func (l *LipsyncResponse) GetCompletedAt() (value *time.Time) {
	if l == nil {
		return
	}
	return l.CompletedAt
}

func (l *LipsyncResponse) GetExpiresAt() (value *time.Time) {
	if l == nil {
		return
	}
	return l.ExpiresAt
}

func (l *LipsyncResponse) SetLipsyncId(lipsyncId string) {
	l.LipsyncId = lipsyncId
}

func (l *LipsyncResponse) SetStatus(status LipsyncResponseStatus) {
	l.Status = status
}

func (l *LipsyncResponse) SetModelId(modelId string) {
	l.ModelId = modelId
}

func (l *LipsyncResponse) SetReference(reference *string) {
	l.Reference = reference
}

func (l *LipsyncResponse) SetDurationS(durationS *float64) {
	l.DurationS = durationS
}

func (l *LipsyncResponse) SetOutputs(outputs *LipsyncOutputs) {
	l.Outputs = outputs
}

func (l *LipsyncResponse) SetError(error *DubbingErrorResponse) {
	l.Error = error
}

func (l *LipsyncResponse) SetCreatedAt(createdAt time.Time) {
	l.CreatedAt = createdAt
}

func (l *LipsyncResponse) SetCompletedAt(completedAt *time.Time) {
	l.CompletedAt = completedAt
}

func (l *LipsyncResponse) SetExpiresAt(expiresAt *time.Time) {
	l.ExpiresAt = expiresAt
}

func (l *LipsyncResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l LipsyncResponse) String() string {
	jsonData, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return "error converting struct: LipsyncResponse to string"
	}
	return string(jsonData)
}

func (l *LipsyncResponse) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, l); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	return nil
}

func (l *LipsyncResponse) MarshalJSON() ([]byte, error) {
	type embed LipsyncResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	return json.Marshal(marshaler)
}
