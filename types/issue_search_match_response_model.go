package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type IssueSearchMatchResponseModel struct {
	Field IssueSearchMatchField `json:"field" xml:"field" required:"true"`
	// Whitespace-collapsed excerpt around the match, with an ellipsis where it was cut.
	Snippet string `json:"snippet" xml:"snippet" required:"true"`
	// Offset of the match in `snippet`.
	HighlightStart int `json:"highlight_start" xml:"highlight_start" required:"true"`
	// Exclusive end offset of the match in `snippet`.
	HighlightEnd int `json:"highlight_end" xml:"highlight_end" required:"true"`
	// The commented turn, set when `field` is 'turn_comment'.
	TurnIndex       *int `json:"turn_index,omitempty" xml:"turn_index,omitempty"`
	extraProperties map[string]interface{}
}

func (i *IssueSearchMatchResponseModel) GetField() (value IssueSearchMatchField) {
	if i == nil {
		return
	}
	return i.Field
}

func (i *IssueSearchMatchResponseModel) GetSnippet() (value string) {
	if i == nil {
		return
	}
	return i.Snippet
}

func (i *IssueSearchMatchResponseModel) GetHighlightStart() (value int) {
	if i == nil {
		return
	}
	return i.HighlightStart
}

func (i *IssueSearchMatchResponseModel) GetHighlightEnd() (value int) {
	if i == nil {
		return
	}
	return i.HighlightEnd
}

func (i *IssueSearchMatchResponseModel) GetTurnIndex() (value *int) {
	if i == nil {
		return
	}
	return i.TurnIndex
}

func (i *IssueSearchMatchResponseModel) SetField(field IssueSearchMatchField) {
	i.Field = field
}

func (i *IssueSearchMatchResponseModel) SetSnippet(snippet string) {
	i.Snippet = snippet
}

func (i *IssueSearchMatchResponseModel) SetHighlightStart(highlightStart int) {
	i.HighlightStart = highlightStart
}

func (i *IssueSearchMatchResponseModel) SetHighlightEnd(highlightEnd int) {
	i.HighlightEnd = highlightEnd
}

func (i *IssueSearchMatchResponseModel) SetTurnIndex(turnIndex *int) {
	i.TurnIndex = turnIndex
}

func (i *IssueSearchMatchResponseModel) GetExtraProperties() map[string]interface{} {
	if i == nil {
		return nil
	}
	return i.extraProperties
}

func (i IssueSearchMatchResponseModel) String() string {
	jsonData, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return "error converting struct: IssueSearchMatchResponseModel to string"
	}
	return string(jsonData)
}

func (i *IssueSearchMatchResponseModel) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, i); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *i)
	if err != nil {
		return err
	}
	i.extraProperties = extraProperties
	return nil
}

func (i *IssueSearchMatchResponseModel) MarshalJSON() ([]byte, error) {
	type embed IssueSearchMatchResponseModel
	var marshaler = struct {
		embed
	}{
		embed: embed(*i),
	}
	return json.Marshal(marshaler)
}
