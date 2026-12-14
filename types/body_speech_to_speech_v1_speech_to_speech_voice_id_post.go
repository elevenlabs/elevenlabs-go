package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
	"io"
)

type BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost struct {
	// ID of the voice to be used. Use the [Get voices](/docs/api-reference/voices/search) endpoint list all the available voices.
	VoiceId string `json:"-" url:"-"`
	// Output format of the generated audio. Formatted as codec_sample_rate_bitrate. So an mp3 with 22.05kHz sample rate at 32kbs is represented as mp3_22050_32. MP3 with 192kbps bitrate requires you to be subscribed to Creator tier or above. PCM and WAV formats with 44.1kHz sample rate requires you to be subscribed to Pro tier or above. Note that the μ-law format (sometimes written mu-law, often approximated as u-law) is commonly used for Twilio audio inputs.
	OutputFormat *ConvertSpeechToSpeechRequestOutputFormat `json:"-" url:"output_format,omitempty" explode:"true" serializationStyle:"form" queryParam:"output_format"`
	// You can turn on latency optimizations at some cost of quality. The best possible final latency varies by model. Possible values:
	// 0 - default mode (no latency optimizations)
	// 1 - normal latency optimizations (about 50% of possible latency improvement of option 3)
	// 2 - strong latency optimizations (about 75% of possible latency improvement of option 3)
	// 3 - max latency optimizations
	// 4 - max latency optimizations, but also with text normalizer turned off for even more latency savings (best latency, but can mispronounce eg numbers and dates).
	//
	// Defaults to None.
	//
	OptimizeStreamingLatency *int `json:"-" url:"optimize_streaming_latency,omitempty" explode:"true" serializationStyle:"form" queryParam:"optimize_streaming_latency"`
	// When enable_logging is set to false zero retention mode will be used for the request. This will mean history features are unavailable for this request, including request stitching. Zero retention mode may only be used by enterprise customers.
	EnableLogging *bool `json:"-" url:"enable_logging,omitempty" explode:"true" serializationStyle:"form" queryParam:"enable_logging"`
	// The audio file which holds the content and emotion that will control the generated speech.
	Audio io.Reader `json:"audio" xml:"audio" required:"true"`
	// Identifier of the model that will be used, you can query them using GET /v1/models. The model needs to have support for speech to speech, you can check this using the can_do_voice_conversion property.
	ModelId *string `json:"model_id,omitempty" xml:"model_id,omitempty"`
	// Voice settings overriding stored settings for the given voice. They are applied only on the given request. Needs to be send as a JSON encoded string.
	VoiceSettings *string `json:"voice_settings,omitempty" xml:"voice_settings,omitempty"`
	// If specified, our system will make a best effort to sample deterministically, such that repeated requests with the same seed and parameters should return the same result. Determinism is not guaranteed. Must be integer between 0 and 4294967295.
	Seed *int `json:"seed,omitempty" xml:"seed,omitempty"`
	// If set, will remove the background noise from your audio input using our audio isolation model. Only applies to Voice Changer.
	RemoveBackgroundNoise *bool `json:"remove_background_noise,omitempty" xml:"remove_background_noise,omitempty"`
	// The format of input audio. Options are 'pcm_s16le_16' or 'other' For `pcm_s16le_16`, the input audio must be 16-bit PCM at a 16kHz sample rate, single channel (mono), and little-endian byte order. Latency will be lower than with passing an encoded waveform.
	FileFormat *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostFileFormat `json:"file_format,omitempty" xml:"file_format,omitempty"`
	// Only usable with Voice Changer v2 models. "speech" matches the source register to the voice; "singing" keeps the sung key (octave lock) and renders with the singing model.
	VoiceChangerMode *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerMode `json:"voice_changer_mode,omitempty" xml:"voice_changer_mode,omitempty"`
	// Only usable with Voice Changer v2 models. Transposes the converted performance by this many semitones, on top of voice_changer_mode.
	PitchShiftSemitones *float64 `json:"pitch_shift_semitones,omitempty" xml:"pitch_shift_semitones,omitempty" min:"-24" max:"24"`
	// Only usable with Voice Changer v2 models. How far the output takes on an accent, from 0 (the speaker's accent, unchanged) to 1 (full): the target voice's own, or target_accent when set.
	AccentStrength *float64 `json:"accent_strength,omitempty" xml:"accent_strength,omitempty" min:"0" max:"1"`
	// Only usable with Voice Changer v2 models, in speech. Where the melody comes from, from 0 (the speaker's contour, in the voice's register) to 1 (a melody in the voice's own intonation). Unset uses the model's default, the speaker's contour.
	MelodyStrength *float64 `json:"melody_strength,omitempty" xml:"melody_strength,omitempty" min:"0" max:"1"`
	// Only usable with Voice Changer v2 models. How far the timing takes on the voice's own, from 0 (the speaker's timing) to 1 (the voice's speaking rate and pause length). Changes the output's duration. Speech only; singing keeps the song's timing.
	CadenceStrength *float64 `json:"cadence_strength,omitempty" xml:"cadence_strength,omitempty" min:"0" max:"1"`
	// Only usable with Voice Changer v2 models. An accent to apply instead of the target voice's own, at accent_strength: one of american, british, australian, canadian, indian, nigerian, scottish, south_african.
	TargetAccent *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent `json:"target_accent,omitempty" xml:"target_accent,omitempty"`
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetVoiceId() (value string) {
	if b == nil {
		return
	}
	return b.VoiceId
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetOutputFormat() (value *ConvertSpeechToSpeechRequestOutputFormat) {
	if b == nil {
		return
	}
	return b.OutputFormat
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetOptimizeStreamingLatency() (value *int) {
	if b == nil {
		return
	}
	return b.OptimizeStreamingLatency
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetEnableLogging() (value *bool) {
	if b == nil {
		return
	}
	return b.EnableLogging
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetAudio() (value io.Reader) {
	if b == nil {
		return
	}
	return b.Audio
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetModelId() (value *string) {
	if b == nil {
		return
	}
	return b.ModelId
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetVoiceSettings() (value *string) {
	if b == nil {
		return
	}
	return b.VoiceSettings
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetSeed() (value *int) {
	if b == nil {
		return
	}
	return b.Seed
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetRemoveBackgroundNoise() (value *bool) {
	if b == nil {
		return
	}
	return b.RemoveBackgroundNoise
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetFileFormat() (value *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostFileFormat) {
	if b == nil {
		return
	}
	return b.FileFormat
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetVoiceChangerMode() (value *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerMode) {
	if b == nil {
		return
	}
	return b.VoiceChangerMode
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetPitchShiftSemitones() (value *float64) {
	if b == nil {
		return
	}
	return b.PitchShiftSemitones
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetAccentStrength() (value *float64) {
	if b == nil {
		return
	}
	return b.AccentStrength
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetMelodyStrength() (value *float64) {
	if b == nil {
		return
	}
	return b.MelodyStrength
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetCadenceStrength() (value *float64) {
	if b == nil {
		return
	}
	return b.CadenceStrength
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetTargetAccent() (value *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent) {
	if b == nil {
		return
	}
	return b.TargetAccent
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetVoiceId(voiceId string) {
	b.VoiceId = voiceId
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetOutputFormat(outputFormat *ConvertSpeechToSpeechRequestOutputFormat) {
	b.OutputFormat = outputFormat
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetOptimizeStreamingLatency(optimizeStreamingLatency *int) {
	b.OptimizeStreamingLatency = optimizeStreamingLatency
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetEnableLogging(enableLogging *bool) {
	b.EnableLogging = enableLogging
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetAudio(audio io.Reader) {
	b.Audio = audio
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetModelId(modelId *string) {
	b.ModelId = modelId
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetVoiceSettings(voiceSettings *string) {
	b.VoiceSettings = voiceSettings
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetSeed(seed *int) {
	b.Seed = seed
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetRemoveBackgroundNoise(removeBackgroundNoise *bool) {
	b.RemoveBackgroundNoise = removeBackgroundNoise
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetFileFormat(fileFormat *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostFileFormat) {
	b.FileFormat = fileFormat
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetVoiceChangerMode(voiceChangerMode *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostVoiceChangerMode) {
	b.VoiceChangerMode = voiceChangerMode
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetPitchShiftSemitones(pitchShiftSemitones *float64) {
	b.PitchShiftSemitones = pitchShiftSemitones
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetAccentStrength(accentStrength *float64) {
	b.AccentStrength = accentStrength
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetMelodyStrength(melodyStrength *float64) {
	b.MelodyStrength = melodyStrength
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetCadenceStrength(cadenceStrength *float64) {
	b.CadenceStrength = cadenceStrength
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) SetTargetAccent(targetAccent *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPostTargetAccent) {
	b.TargetAccent = targetAccent
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) GetExtraProperties() map[string]interface{} {
	return nil
}

func (b BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) String() string {
	jsonData, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "error converting struct: BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost to string"
	}
	return string(jsonData)
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) UnmarshalJSON(data []byte) error {
	return unmarshal.UnmarshalNullable(data, b)
}

func (b *BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost) MarshalJSON() ([]byte, error) {
	type embed BodySpeechToSpeechV1SpeechToSpeechVoiceIdPost
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	return json.Marshal(marshaler)
}
