package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionConversationAnalysis struct {
	Title   *string `json:"title" xml:"title" required:"true"`
	Summary *string `json:"summary" xml:"summary" required:"true"`
	// What the caller wanted, e.g. Book Appointment.
	Intent   *string         `json:"intent" xml:"intent" required:"true"`
	Priority *PriorityIntent `json:"priority" xml:"priority" required:"true"`
	// As the app's Spam view shows it: the owner's own decision when they made one, else the call analysis', which never counts an emergency or a call that produced a booking, order or quote.
	IsSpam          bool `json:"is_spam" xml:"is_spam" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionConversationAnalysis) GetTitle() (value *string) {
	if r == nil {
		return
	}
	return r.Title
}

func (r *ReceptionConversationAnalysis) GetSummary() (value *string) {
	if r == nil {
		return
	}
	return r.Summary
}

func (r *ReceptionConversationAnalysis) GetIntent() (value *string) {
	if r == nil {
		return
	}
	return r.Intent
}

func (r *ReceptionConversationAnalysis) GetPriority() (value *PriorityIntent) {
	if r == nil {
		return
	}
	return r.Priority
}

func (r *ReceptionConversationAnalysis) GetIsSpam() (value bool) {
	if r == nil {
		return
	}
	return r.IsSpam
}

func (r *ReceptionConversationAnalysis) SetTitle(title *string) {
	r.Title = title
}

func (r *ReceptionConversationAnalysis) SetSummary(summary *string) {
	r.Summary = summary
}

func (r *ReceptionConversationAnalysis) SetIntent(intent *string) {
	r.Intent = intent
}

func (r *ReceptionConversationAnalysis) SetPriority(priority *PriorityIntent) {
	r.Priority = priority
}

func (r *ReceptionConversationAnalysis) SetIsSpam(isSpam bool) {
	r.IsSpam = isSpam
}

func (r *ReceptionConversationAnalysis) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionConversationAnalysis) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionConversationAnalysis to string"
	}
	return string(jsonData)
}

func (r *ReceptionConversationAnalysis) UnmarshalJSON(data []byte) error {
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

func (r *ReceptionConversationAnalysis) MarshalJSON() ([]byte, error) {
	type embed ReceptionConversationAnalysis
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
