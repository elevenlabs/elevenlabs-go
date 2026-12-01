package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// Request body for the Creatify Aurora 2.0 lipsync video model.
type CreatifyAurora2Request struct {
	// Include to send the generation's result to the workspace's configured flows webhooks once it completes or fails. The webhook payload matches the terminal response of the corresponding GET endpoint.
	Webhook *WebhookTarget `json:"webhook,omitempty" xml:"webhook,omitempty"`
	// The model to use for the generation.
	modelId string
	Image   *ImageReference `json:"image" xml:"image" required:"true"`
	Audio   *AudioReference `json:"audio" xml:"audio" required:"true"`
	// The resolution of the output video.
	Resolution      *CreatifyAurora2RequestResolution `json:"resolution,omitempty" xml:"resolution,omitempty"`
	extraProperties map[string]interface{}
}

func (c *CreatifyAurora2Request) GetWebhook() (value *WebhookTarget) {
	if c == nil {
		return
	}
	return c.Webhook
}

func (c *CreatifyAurora2Request) GetImage() (value *ImageReference) {
	if c == nil {
		return
	}
	return c.Image
}

func (c *CreatifyAurora2Request) GetAudio() (value *AudioReference) {
	if c == nil {
		return
	}
	return c.Audio
}

func (c *CreatifyAurora2Request) GetResolution() (value *CreatifyAurora2RequestResolution) {
	if c == nil {
		return
	}
	return c.Resolution
}

func (c *CreatifyAurora2Request) SetWebhook(webhook *WebhookTarget) {
	c.Webhook = webhook
}

func (c *CreatifyAurora2Request) SetImage(image *ImageReference) {
	c.Image = image
}

func (c *CreatifyAurora2Request) SetAudio(audio *AudioReference) {
	c.Audio = audio
}

func (c *CreatifyAurora2Request) SetResolution(resolution *CreatifyAurora2RequestResolution) {
	c.Resolution = resolution
}

func (c *CreatifyAurora2Request) ModelId() string {
	return c.modelId
}

func (c *CreatifyAurora2Request) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c CreatifyAurora2Request) String() string {
	jsonData, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "error converting struct: CreatifyAurora2Request to string"
	}
	return string(jsonData)
}

func (c *CreatifyAurora2Request) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, c); err != nil {
		return err
	}
	var literals struct {
		ModelId *string `json:"model_id"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.ModelId != nil && *literals.ModelId != "creatify-aurora-2" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", c, "creatify-aurora-2", *literals.ModelId)
	}
	c.modelId = "creatify-aurora-2"
	extraProperties, err := internal.ExtractExtraProperties(data, *c, "model_id")
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	return nil
}

func (c *CreatifyAurora2Request) MarshalJSON() ([]byte, error) {
	type embed CreatifyAurora2Request
	var marshaler = struct {
		embed
		ModelId string `json:"model_id"`
	}{
		embed:   embed(*c),
		ModelId: "creatify-aurora-2",
	}
	return json.Marshal(marshaler)
}
