package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

// Voice settings for the connection.
type TextToDialogueMultiClientMessageVoiceSettings struct {
	// Determines how stable the voice is and the randomness between each generation. Lower values introduce broader emotional range for the voice. Higher values can result in a monotonous voice with limited emotion.
	Stability *float64 `json:"stability,omitempty" xml:"stability,omitempty" min:"0" max:"1"`
	// Determines how strongly the model is guided while generating. Higher values make the model adhere more closely to the voice, at the cost of variation. Not supported by every model.
	Similarity *float64 `json:"similarity,omitempty" xml:"similarity,omitempty" min:"0" max:"1"`
	// Controls how closely the output matches your professional voice clone samples (0–1). Lower values sound more versatile, while higher values preserve more of the original voice characteristics. We recommend 0 for most use cases, but if you do run into issues 0.5 could be a good fallback. Applies only to professional voice clones fine-tuned for the selected v4 model.
	CloneStrength   *float64 `json:"clone_strength,omitempty" xml:"clone_strength,omitempty" min:"0" max:"1"`
	extraProperties map[string]interface{}
}

func (t *TextToDialogueMultiClientMessageVoiceSettings) GetStability() (value *float64) {
	if t == nil {
		return
	}
	return t.Stability
}

func (t *TextToDialogueMultiClientMessageVoiceSettings) GetSimilarity() (value *float64) {
	if t == nil {
		return
	}
	return t.Similarity
}

func (t *TextToDialogueMultiClientMessageVoiceSettings) GetCloneStrength() (value *float64) {
	if t == nil {
		return
	}
	return t.CloneStrength
}

func (t *TextToDialogueMultiClientMessageVoiceSettings) SetStability(stability *float64) {
	t.Stability = stability
}

func (t *TextToDialogueMultiClientMessageVoiceSettings) SetSimilarity(similarity *float64) {
	t.Similarity = similarity
}

func (t *TextToDialogueMultiClientMessageVoiceSettings) SetCloneStrength(cloneStrength *float64) {
	t.CloneStrength = cloneStrength
}

func (t *TextToDialogueMultiClientMessageVoiceSettings) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t TextToDialogueMultiClientMessageVoiceSettings) String() string {
	jsonData, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "error converting struct: TextToDialogueMultiClientMessageVoiceSettings to string"
	}
	return string(jsonData)
}

func (t *TextToDialogueMultiClientMessageVoiceSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler TextToDialogueMultiClientMessageVoiceSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TextToDialogueMultiClientMessageVoiceSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	return nil
}

func (t *TextToDialogueMultiClientMessageVoiceSettings) MarshalJSON() ([]byte, error) {
	type embed TextToDialogueMultiClientMessageVoiceSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	return json.Marshal(marshaler)
}
