package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ConvAiWebhooks struct {
	PostCallWebhookId *string `json:"post_call_webhook_id,omitempty" xml:"post_call_webhook_id,omitempty"`
	// List of event types to send via webhook. Options: transcript, audio, call_initiation_failure, answering_machine_detection, unredacted_transcript, unredacted_audio.
	Events           []WebhookEventType       `json:"events,omitempty" xml:"events,omitempty"`
	TranscriptFormat *WebhookTranscriptFormat `json:"transcript_format,omitempty" xml:"transcript_format,omitempty"`
	// When the transcript format is OpenTelemetry, send the webhook envelope around the OTLP export. Set false to POST the export itself. Stored as true for every other transcript format.
	IncludeEnvelope *bool `json:"include_envelope,omitempty" xml:"include_envelope,omitempty"`
	// When true, JSON post-call transcription webhooks omit the turn-by-turn transcript. Analysis, metadata, and other conversation fields are still sent. Ignored for OpenTelemetry transcript format.
	ExcludeTranscript *bool `json:"exclude_transcript,omitempty" xml:"exclude_transcript,omitempty"`
	// When true, JSON post-call transcription and analysis webhooks send a smaller payload with the same structure. It leaves out:
	// - null, `{}` and `[]` fields, and `false` booleans in transcript turns (a missing boolean means `false`);
	// - fields that repeat another one, such as the `analysis` `*_list` copies (the keyed results and `scoped` stay), `detailed_model_usage`, `system__conversation_history`, the `system__time` variables, and a tool result's parsed `result`;
	// - `metadata.features_usage` and each data collection item's `json_schema.description`.
	//
	// Combines with `exclude_transcript`. Ignored for the OpenTelemetry format.
	LitePayload *bool `json:"lite_payload,omitempty" xml:"lite_payload,omitempty"`
	// When true, post-call audio webhooks carry a download link to the stored recording (`audio_url`, valid for 24 hours) instead of the base64 MP3 (`full_audio`). Cannot be enabled in zero retention mode or with conversation encryption. The MP3 is still sent when the recording is not stored, and for unredacted audio.
	AudioAsUrl *bool `json:"audio_as_url,omitempty" xml:"audio_as_url,omitempty"`
	// DEPRECATED: Use 'events' field instead. Whether to send audio data with post-call webhooks for ConvAI conversations
	SendAudio       *bool `json:"send_audio,omitempty" xml:"send_audio,omitempty"`
	extraProperties map[string]interface{}
}

func (c *ConvAiWebhooks) GetPostCallWebhookId() (value *string) {
	if c == nil {
		return
	}
	return c.PostCallWebhookId
}

func (c *ConvAiWebhooks) GetEvents() (value []WebhookEventType) {
	if c == nil {
		return
	}
	return c.Events
}

func (c *ConvAiWebhooks) GetTranscriptFormat() (value *WebhookTranscriptFormat) {
	if c == nil {
		return
	}
	return c.TranscriptFormat
}

func (c *ConvAiWebhooks) GetIncludeEnvelope() (value *bool) {
	if c == nil {
		return
	}
	return c.IncludeEnvelope
}

func (c *ConvAiWebhooks) GetExcludeTranscript() (value *bool) {
	if c == nil {
		return
	}
	return c.ExcludeTranscript
}

func (c *ConvAiWebhooks) GetLitePayload() (value *bool) {
	if c == nil {
		return
	}
	return c.LitePayload
}

func (c *ConvAiWebhooks) GetAudioAsUrl() (value *bool) {
	if c == nil {
		return
	}
	return c.AudioAsUrl
}

func (c *ConvAiWebhooks) GetSendAudio() (value *bool) {
	if c == nil {
		return
	}
	return c.SendAudio
}

func (c *ConvAiWebhooks) SetPostCallWebhookId(postCallWebhookId *string) {
	c.PostCallWebhookId = postCallWebhookId
}

func (c *ConvAiWebhooks) SetEvents(events []WebhookEventType) {
	c.Events = events
}

func (c *ConvAiWebhooks) SetTranscriptFormat(transcriptFormat *WebhookTranscriptFormat) {
	c.TranscriptFormat = transcriptFormat
}

func (c *ConvAiWebhooks) SetIncludeEnvelope(includeEnvelope *bool) {
	c.IncludeEnvelope = includeEnvelope
}

func (c *ConvAiWebhooks) SetExcludeTranscript(excludeTranscript *bool) {
	c.ExcludeTranscript = excludeTranscript
}

func (c *ConvAiWebhooks) SetLitePayload(litePayload *bool) {
	c.LitePayload = litePayload
}

func (c *ConvAiWebhooks) SetAudioAsUrl(audioAsUrl *bool) {
	c.AudioAsUrl = audioAsUrl
}

func (c *ConvAiWebhooks) SetSendAudio(sendAudio *bool) {
	c.SendAudio = sendAudio
}

func (c *ConvAiWebhooks) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c ConvAiWebhooks) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: ConvAiWebhooks to string"
	}
	return string(jsonData)
}

func (c *ConvAiWebhooks) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, c); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	return nil
}

func (c *ConvAiWebhooks) MarshalJSON() ([]byte, error) {
	type embed ConvAiWebhooks
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	return json.Marshal(marshaler)
}
