package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
)

type KnowledgeBaseToolResultModelEntriesItem struct {
	Type     string
	Chunk    *KnowledgeBaseChunkEntry
	Document *KnowledgeBaseDocumentEntry
}

func (k *KnowledgeBaseToolResultModelEntriesItem) GetChunk() *KnowledgeBaseChunkEntry {
	if k == nil {
		return nil
	}
	if k.Chunk == nil {
		return nil
	}
	return k.Chunk
}

func (k *KnowledgeBaseToolResultModelEntriesItem) GetDocument() *KnowledgeBaseDocumentEntry {
	if k == nil {
		return nil
	}
	if k.Document == nil {
		return nil
	}
	return k.Document
}

func (k *KnowledgeBaseToolResultModelEntriesItem) GetType() string {
	if k == nil {
		return ""
	}
	return k.Type
}

func (k *KnowledgeBaseToolResultModelEntriesItem) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	k.Type = unmarshaler.Type
	if unmarshaler.Type == "" {
		return fmt.Errorf("%T did not include discriminant type", k)
	}
	switch unmarshaler.Type {
	case "chunk":
		value := new(KnowledgeBaseChunkEntry)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		k.Chunk = value
	case "document":
		value := new(KnowledgeBaseDocumentEntry)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		k.Document = value
	}
	return nil
}

func (k KnowledgeBaseToolResultModelEntriesItem) MarshalJSON() ([]byte, error) {
	if err := k.validate(); err != nil {
		return nil, err
	}
	if k.Chunk != nil {
		return internal.MarshalJSONWithDiscriminant(k.Chunk, "type", "chunk")
	}
	if k.Document != nil {
		return internal.MarshalJSONWithDiscriminant(k.Document, "type", "document")
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", k)
}

type KnowledgeBaseToolResultModelEntriesItemVisitor interface {
	VisitChunk(*KnowledgeBaseChunkEntry) error
	VisitDocument(*KnowledgeBaseDocumentEntry) error
}

func (k *KnowledgeBaseToolResultModelEntriesItem) Accept(visitor KnowledgeBaseToolResultModelEntriesItemVisitor) error {
	if k.Chunk != nil {
		return visitor.VisitChunk(k.Chunk)
	}
	if k.Document != nil {
		return visitor.VisitDocument(k.Document)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", k)
}

func (k *KnowledgeBaseToolResultModelEntriesItem) validate() error {
	if k == nil {
		return fmt.Errorf("type %T is nil", k)
	}
	var fields []string
	if k.Chunk != nil {
		fields = append(fields, "chunk")
	}
	if k.Document != nil {
		fields = append(fields, "document")
	}
	if len(fields) == 0 {
		if k.Type != "" {
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", k, k.Type)
		}
		return fmt.Errorf("type %T is empty", k)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", k, fields)
	}
	if k.Type != "" {
		field := fields[0]
		if k.Type != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				k,
				k.Type,
				k,
			)
		}
	}
	return nil
}
