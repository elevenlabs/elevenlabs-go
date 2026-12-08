package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

// Request body for the OpenAI GPT Image 2.6 Sunburst model.
type GptImage26SunburstRequest struct {
	// Include to send the generation's result to the workspace's configured flows webhooks once it completes or fails. The webhook payload matches the terminal response of the corresponding GET endpoint.
	Webhook *WebhookTarget `json:"webhook,omitempty" xml:"webhook,omitempty"`
	// A text description of the image to generate.
	Prompt string `json:"prompt" xml:"prompt" required:"true"`
	// Up to 10 reference images to edit or draw from.
	Images []*ImageReference `json:"images,omitempty" xml:"images,omitempty" maxItems:"10"`
	// An image whose fully transparent areas mark where the first reference image may be edited; requires `images`.
	Mask *ImageReference `json:"mask,omitempty" xml:"mask,omitempty"`
	// The quality of the output image.
	Quality *GptImage26SunburstRequestQuality `json:"quality,omitempty" xml:"quality,omitempty"`
	// The aspect ratio of the output image. With `auto`, the model picks an aspect ratio based on the inputs.
	AspectRatio *GptImage26SunburstRequestAspectRatio `json:"aspect_ratio,omitempty" xml:"aspect_ratio,omitempty"`
	// The resolution of the output image.
	Resolution *GptImage26SunburstRequestResolution `json:"resolution,omitempty" xml:"resolution,omitempty"`
	// The background of the output image. With `auto`, the model picks the background that suits the image.
	Background *GptImage1RequestBackground `json:"background,omitempty" xml:"background,omitempty"`
	// The model to use for the generation.
	modelId         string
	extraProperties map[string]interface{}
}

func (g *GptImage26SunburstRequest) GetWebhook() (value *WebhookTarget) {
	if g == nil {
		return
	}
	return g.Webhook
}

func (g *GptImage26SunburstRequest) GetPrompt() (value string) {
	if g == nil {
		return
	}
	return g.Prompt
}

func (g *GptImage26SunburstRequest) GetImages() (value []*ImageReference) {
	if g == nil {
		return
	}
	return g.Images
}

func (g *GptImage26SunburstRequest) GetMask() (value *ImageReference) {
	if g == nil {
		return
	}
	return g.Mask
}

func (g *GptImage26SunburstRequest) GetQuality() (value *GptImage26SunburstRequestQuality) {
	if g == nil {
		return
	}
	return g.Quality
}

func (g *GptImage26SunburstRequest) GetAspectRatio() (value *GptImage26SunburstRequestAspectRatio) {
	if g == nil {
		return
	}
	return g.AspectRatio
}

func (g *GptImage26SunburstRequest) GetResolution() (value *GptImage26SunburstRequestResolution) {
	if g == nil {
		return
	}
	return g.Resolution
}

func (g *GptImage26SunburstRequest) GetBackground() (value *GptImage1RequestBackground) {
	if g == nil {
		return
	}
	return g.Background
}

func (g *GptImage26SunburstRequest) SetWebhook(webhook *WebhookTarget) {
	g.Webhook = webhook
}

func (g *GptImage26SunburstRequest) SetPrompt(prompt string) {
	g.Prompt = prompt
}

func (g *GptImage26SunburstRequest) SetImages(images []*ImageReference) {
	g.Images = images
}

func (g *GptImage26SunburstRequest) SetMask(mask *ImageReference) {
	g.Mask = mask
}

func (g *GptImage26SunburstRequest) SetQuality(quality *GptImage26SunburstRequestQuality) {
	g.Quality = quality
}

func (g *GptImage26SunburstRequest) SetAspectRatio(aspectRatio *GptImage26SunburstRequestAspectRatio) {
	g.AspectRatio = aspectRatio
}

func (g *GptImage26SunburstRequest) SetResolution(resolution *GptImage26SunburstRequestResolution) {
	g.Resolution = resolution
}

func (g *GptImage26SunburstRequest) SetBackground(background *GptImage1RequestBackground) {
	g.Background = background
}

func (g *GptImage26SunburstRequest) ModelId() string {
	return g.modelId
}

func (g *GptImage26SunburstRequest) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g GptImage26SunburstRequest) String() string {
	jsonData, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return "error converting struct: GptImage26SunburstRequest to string"
	}
	return string(jsonData)
}

func (g *GptImage26SunburstRequest) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, g); err != nil {
		return err
	}
	var literals struct {
		ModelId *string `json:"model_id"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.ModelId != nil && *literals.ModelId != "gpt-image-2.6-sunburst" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", g, "gpt-image-2.6-sunburst", *literals.ModelId)
	}
	g.modelId = "gpt-image-2.6-sunburst"
	extraProperties, err := internal.ExtractExtraProperties(data, *g, "model_id")
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	return nil
}

func (g *GptImage26SunburstRequest) MarshalJSON() ([]byte, error) {
	type embed GptImage26SunburstRequest
	var marshaler = struct {
		embed
		ModelId string `json:"model_id"`
	}{
		embed:   embed(*g),
		ModelId: "gpt-image-2.6-sunburst",
	}
	return json.Marshal(marshaler)
}
