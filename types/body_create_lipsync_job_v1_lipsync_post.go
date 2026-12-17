package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type BodyCreateLipsyncJobV1LipsyncPost struct {
	// The video to lipsync, of at most 3 GiB and 60 minutes. Provide this or `video_url`, not both.
	VideoFile *string `json:"video_file,omitempty" xml:"video_file,omitempty"`
	// Public HTTP(S) URL the video is fetched from server-side, subject to the same limits as `video_file`. Provide this or `video_file`, not both.
	VideoUrl *string `json:"video_url,omitempty" xml:"video_url,omitempty"`
	// Optional audio to lipsync the video to, replacing its own audio track: an audio file, or a video file whose audio track is used, of at most 3 GiB. It must not be longer than the video. Provide at most one of this or `audio_url`.
	AudioFile *string `json:"audio_file,omitempty" xml:"audio_file,omitempty"`
	// Public HTTP(S) URL of optional audio to lipsync the video to, fetched server-side, subject to the same limits as `audio_file`. Provide at most one of this or `audio_file`.
	AudioUrl *string `json:"audio_url,omitempty" xml:"audio_url,omitempty"`
	// Identifier of the lipsync model to use.
	ModelId *string `json:"model_id,omitempty" xml:"model_id,omitempty"`
	// Optional free-form string (at most 500 characters) to identify the job on your end. Stored and echoed back verbatim; it does not affect the lipsync.
	Reference *string `json:"reference,omitempty" xml:"reference,omitempty"`
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) GetVideoFile() (value *string) {
	if b == nil {
		return
	}
	return b.VideoFile
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) GetVideoUrl() (value *string) {
	if b == nil {
		return
	}
	return b.VideoUrl
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) GetAudioFile() (value *string) {
	if b == nil {
		return
	}
	return b.AudioFile
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) GetAudioUrl() (value *string) {
	if b == nil {
		return
	}
	return b.AudioUrl
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) GetModelId() (value *string) {
	if b == nil {
		return
	}
	return b.ModelId
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) GetReference() (value *string) {
	if b == nil {
		return
	}
	return b.Reference
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) SetVideoFile(videoFile *string) {
	b.VideoFile = videoFile
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) SetVideoUrl(videoUrl *string) {
	b.VideoUrl = videoUrl
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) SetAudioFile(audioFile *string) {
	b.AudioFile = audioFile
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) SetAudioUrl(audioUrl *string) {
	b.AudioUrl = audioUrl
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) SetModelId(modelId *string) {
	b.ModelId = modelId
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) SetReference(reference *string) {
	b.Reference = reference
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodyCreateLipsyncJobV1LipsyncPost) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodyCreateLipsyncJobV1LipsyncPost to string"
	}
	return string(jsonData)
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, b)
}

func (b *BodyCreateLipsyncJobV1LipsyncPost) MarshalJSON() ([]byte, error) {
	type embed BodyCreateLipsyncJobV1LipsyncPost
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
