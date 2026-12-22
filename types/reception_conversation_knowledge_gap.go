package types

import (
	"encoding/json"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type ReceptionConversationKnowledgeGap struct {
	KnowledgeGapId string `json:"knowledge_gap_id" xml:"knowledge_gap_id" required:"true"`
	// What the caller asked that the receptionist could not answer.
	Question        string                      `json:"question" xml:"question" required:"true"`
	Answer          string                      `json:"answer" xml:"answer" required:"true"`
	Status          ReceptionKnowledgeGapStatus `json:"status" xml:"status" required:"true"`
	CreatedAtUnix   int                         `json:"created_at_unix" xml:"created_at_unix" required:"true"`
	extraProperties map[string]interface{}
}

func (r *ReceptionConversationKnowledgeGap) GetKnowledgeGapId() (value string) {
	if r == nil {
		return
	}
	return r.KnowledgeGapId
}

func (r *ReceptionConversationKnowledgeGap) GetQuestion() (value string) {
	if r == nil {
		return
	}
	return r.Question
}

func (r *ReceptionConversationKnowledgeGap) GetAnswer() (value string) {
	if r == nil {
		return
	}
	return r.Answer
}

func (r *ReceptionConversationKnowledgeGap) GetStatus() (value ReceptionKnowledgeGapStatus) {
	if r == nil {
		return
	}
	return r.Status
}

func (r *ReceptionConversationKnowledgeGap) GetCreatedAtUnix() (value int) {
	if r == nil {
		return
	}
	return r.CreatedAtUnix
}

func (r *ReceptionConversationKnowledgeGap) SetKnowledgeGapId(knowledgeGapId string) {
	r.KnowledgeGapId = knowledgeGapId
}

func (r *ReceptionConversationKnowledgeGap) SetQuestion(question string) {
	r.Question = question
}

func (r *ReceptionConversationKnowledgeGap) SetAnswer(answer string) {
	r.Answer = answer
}

func (r *ReceptionConversationKnowledgeGap) SetStatus(status ReceptionKnowledgeGapStatus) {
	r.Status = status
}

func (r *ReceptionConversationKnowledgeGap) SetCreatedAtUnix(createdAtUnix int) {
	r.CreatedAtUnix = createdAtUnix
}

func (r *ReceptionConversationKnowledgeGap) GetExtraProperties() map[string]interface{} {
	if r == nil {
		return nil
	}
	return r.extraProperties
}

func (r ReceptionConversationKnowledgeGap) String() string {
	jsonData, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "error converting struct: ReceptionConversationKnowledgeGap to string"
	}
	return string(jsonData)
}

func (r *ReceptionConversationKnowledgeGap) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, r); err != nil {
		return err
	}
	type alias ReceptionConversationKnowledgeGap
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = ReceptionConversationKnowledgeGap(tmp)
	extraProperties, err := internal.ExtractExtraProperties(data, *r)
	if err != nil {
		return err
	}
	r.extraProperties = extraProperties
	return nil
}

func (r *ReceptionConversationKnowledgeGap) MarshalJSON() ([]byte, error) {
	type embed ReceptionConversationKnowledgeGap
	var marshaler = struct {
		embed
	}{
		embed: embed(*r),
	}
	return json.Marshal(marshaler)
}
