package types

import (
	"encoding/json"
	"fmt"
)

type SendAudioChunk struct {
	InputAudioChunk *InputAudioChunk
	UpdateKeyterms  *UpdateKeyterms
	typ             string
}

func (s *SendAudioChunk) GetInputAudioChunk() *InputAudioChunk {
	if s == nil {
		return nil
	}
	if s.InputAudioChunk == nil {
		return nil
	}
	return s.InputAudioChunk
}

func (s *SendAudioChunk) GetUpdateKeyterms() *UpdateKeyterms {
	if s == nil {
		return nil
	}
	if s.UpdateKeyterms == nil {
		return nil
	}
	return s.UpdateKeyterms
}

func (s *SendAudioChunk) UnmarshalJSON(data []byte) error {
	var unionKeys map[string]json.RawMessage
	_ = json.Unmarshal(data, &unionKeys)
	hasLiteral := func(key string, want interface{}) bool {
		raw, ok := unionKeys[key]
		if !ok {
			return false
		}
		var got interface{}
		return json.Unmarshal(raw, &got) == nil && got == want
	}
	matchedLiteral := false
	if hasLiteral("message_type", "update_keyterms") {
		matchedLiteral = true
		var valueUpdateKeytermsLiteral *UpdateKeyterms
		if err := json.Unmarshal(data, &valueUpdateKeytermsLiteral); err == nil {
			s.typ = "UpdateKeyterms"
			s.UpdateKeyterms = valueUpdateKeytermsLiteral
			return nil
		}
	}
	if matchedLiteral {
		return fmt.Errorf("%s cannot be deserialized as a %T", data, s)
	}
	var valueInputAudioChunk *InputAudioChunk
	if err := json.Unmarshal(data, &valueInputAudioChunk); err == nil {
		s.typ = "InputAudioChunk"
		s.InputAudioChunk = valueInputAudioChunk
		return nil
	}
	var valueUpdateKeyterms *UpdateKeyterms
	if err := json.Unmarshal(data, &valueUpdateKeyterms); err == nil {
		s.typ = "UpdateKeyterms"
		s.UpdateKeyterms = valueUpdateKeyterms
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, s)
}

func (s SendAudioChunk) MarshalJSON() ([]byte, error) {
	if s.typ == "InputAudioChunk" || s.InputAudioChunk != nil {
		return json.Marshal(s.InputAudioChunk)
	}
	if s.typ == "UpdateKeyterms" || s.UpdateKeyterms != nil {
		return json.Marshal(s.UpdateKeyterms)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", s)
}

type SendAudioChunkVisitor interface {
	VisitInputAudioChunk(*InputAudioChunk) error
	VisitUpdateKeyterms(*UpdateKeyterms) error
}

func (s *SendAudioChunk) Accept(visitor SendAudioChunkVisitor) error {
	if s.typ == "InputAudioChunk" || s.InputAudioChunk != nil {
		return visitor.VisitInputAudioChunk(s.InputAudioChunk)
	}
	if s.typ == "UpdateKeyterms" || s.UpdateKeyterms != nil {
		return visitor.VisitUpdateKeyterms(s.UpdateKeyterms)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", s)
}
