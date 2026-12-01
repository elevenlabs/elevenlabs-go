package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type RenderedUserMemoryFact struct {
	// ID of the fact, to delete it on its own.
	Id string `json:"id" xml:"id" required:"true"`
	// What the fact is about, e.g. `diet`.
	Attribute string `json:"attribute" xml:"attribute" required:"true"`
	// The fact itself, e.g. `Is vegetarian.`
	Text string `json:"text" xml:"text" required:"true"`
	// When it became true, or for an event when it happened.
	ValidFrom *string `json:"valid_from,omitempty" xml:"valid_from,omitempty"`
	// When it stopped being true.
	ValidTo *string `json:"valid_to,omitempty" xml:"valid_to,omitempty"`
	// When agents learned it.
	LearnedAtUnixSecs int `json:"learned_at_unix_secs" xml:"learned_at_unix_secs" required:"true"`
	// When agents stopped believing it. Unset while still believed.
	InvalidatedAtUnixSecs *int `json:"invalidated_at_unix_secs,omitempty" xml:"invalidated_at_unix_secs,omitempty"`
	// How many times the user has said it.
	ReferenceCount int `json:"reference_count" xml:"reference_count" required:"true"`
	// The latest conversation in which the user said it.
	LastSeenConversationId string `json:"last_seen_conversation_id" xml:"last_seen_conversation_id" required:"true"`
	extraProperties        map[string]interface{}
}

func (r *RenderedUserMemoryFact) GetId() (value string) {
	if r == nil {
		return
	}
	return r.Id
}

func (r *RenderedUserMemoryFact) GetAttribute() (value string) {
	if r == nil {
		return
	}
	return r.Attribute
}

func (r *RenderedUserMemoryFact) GetText() (value string) {
	if r == nil {
		return
	}
	return r.Text
}

func (r *RenderedUserMemoryFact) GetValidFrom() (value *string) {
	if r == nil {
		return
	}
	return r.ValidFrom
}

func (r *RenderedUserMemoryFact) GetValidTo() (value *string) {
	if r == nil {
		return
	}
	return r.ValidTo
}

func (r *RenderedUserMemoryFact) GetLearnedAtUnixSecs() (value int) {
	if r == nil {
		return
	}
	return r.LearnedAtUnixSecs
}

func (r *RenderedUserMemoryFact) GetInvalidatedAtUnixSecs() (value *int) {
	if r == nil {
		return
	}
	return r.InvalidatedAtUnixSecs
}

func (r *RenderedUserMemoryFact) GetReferenceCount() (value int) {
	if r == nil {
		return
	}
	return r.ReferenceCount
}

func (r *RenderedUserMemoryFact) GetLastSeenConversationId() (value string) {
	if r == nil {
		return
	}
	return r.LastSeenConversationId
}

func (r *RenderedUserMemoryFact) SetId(id string) {
	r.Id = id
}

func (r *RenderedUserMemoryFact) SetAttribute(attribute string) {
	r.Attribute = attribute
}

func (r *RenderedUserMemoryFact) SetText(text string) {
	r.Text = text
}

func (r *RenderedUserMemoryFact) SetValidFrom(validFrom *string) {
	r.ValidFrom = validFrom
}

func (r *RenderedUserMemoryFact) SetValidTo(validTo *string) {
	r.ValidTo = validTo
}

func (r *RenderedUserMemoryFact) SetLearnedAtUnixSecs(learnedAtUnixSecs int) {
	r.LearnedAtUnixSecs = learnedAtUnixSecs
}

func (r *RenderedUserMemoryFact) SetInvalidatedAtUnixSecs(invalidatedAtUnixSecs *int) {
	r.InvalidatedAtUnixSecs = invalidatedAtUnixSecs
}

func (r *RenderedUserMemoryFact) SetReferenceCount(referenceCount int) {
	r.ReferenceCount = referenceCount
}

func (r *RenderedUserMemoryFact) SetLastSeenConversationId(lastSeenConversationId string) {
	r.LastSeenConversationId = lastSeenConversationId
}

func (r *RenderedUserMemoryFact) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r RenderedUserMemoryFact) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: RenderedUserMemoryFact to string"
	}
	return string(jsonData)
}

func (r *RenderedUserMemoryFact) UnmarshalJSON(data []byte) error {
	data = internal.ParseDateFields(data, "valid_from", "valid_to")
	if err := unmarshal.UnmarshalNullable(data, r); err != nil {
		return err
	}
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *RenderedUserMemoryFact) MarshalJSON() ([]byte, error) {
	type embed RenderedUserMemoryFact
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return internal.FormatDateFields("valid_from", "valid_to")(json.Marshal(marshaler))
}
