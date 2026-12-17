package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// Signed, time-limited download URLs for a lipsync job's outputs.
type LipsyncOutputs struct {
	// Signed URL for the lipsynced video, in MP4. The link is valid for at least one hour after it is issued; re-read the job for a fresh one.
	SyncedVideo     *string `json:"synced_video,omitempty" xml:"synced_video,omitempty"`
	extraProperties map[string]interface{}
}

func (l *LipsyncOutputs) GetSyncedVideo() (value *string) {
	if l == nil {
		return
	}
	return l.SyncedVideo
}

func (l *LipsyncOutputs) SetSyncedVideo(syncedVideo *string) {
	l.SyncedVideo = syncedVideo
}

func (l *LipsyncOutputs) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l LipsyncOutputs) String() string {
	jsonData, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return "error converting struct: LipsyncOutputs to string"
	}
	return string(jsonData)
}

func (l *LipsyncOutputs) UnmarshalJSON(data []byte) error {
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

func (l *LipsyncOutputs) MarshalJSON() ([]byte, error) {
	type embed LipsyncOutputs
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	return json.Marshal(marshaler)
}
