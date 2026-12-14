package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type KnowledgeBaseChunkEntry struct {
	type_           string
	DocumentId      string  `json:"document_id" xml:"document_id" required:"true"`
	Content         string  `json:"content" xml:"content" required:"true"`
	SourceUrl       *string `json:"source_url,omitempty" xml:"source_url,omitempty"`
	extraProperties map[string]interface{}
}

func (k *KnowledgeBaseChunkEntry) GetDocumentId() (value string) {
	if k == nil {
		return
	}
	return k.DocumentId
}

func (k *KnowledgeBaseChunkEntry) GetContent() (value string) {
	if k == nil {
		return
	}
	return k.Content
}

func (k *KnowledgeBaseChunkEntry) GetSourceUrl() (value *string) {
	if k == nil {
		return
	}
	return k.SourceUrl
}

func (k *KnowledgeBaseChunkEntry) SetDocumentId(documentId string) {
	k.DocumentId = documentId
}

func (k *KnowledgeBaseChunkEntry) SetContent(content string) {
	k.Content = content
}

func (k *KnowledgeBaseChunkEntry) SetSourceUrl(sourceUrl *string) {
	k.SourceUrl = sourceUrl
}

func (k *KnowledgeBaseChunkEntry) Type() string {
	return k.type_
}

func (k *KnowledgeBaseChunkEntry) GetExtraProperties() map[string]interface{} {
	if k == nil {
		return nil
	}
	return k.extraProperties
}

func (k KnowledgeBaseChunkEntry) String() string {
	jsonData, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return "error converting struct: KnowledgeBaseChunkEntry to string"
	}
	return string(jsonData)
}

func (k *KnowledgeBaseChunkEntry) UnmarshalJSON(data []byte) error {
	if err := unmarshal.UnmarshalNullable(data, k); err != nil {
		return err
	}
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "chunk" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", k, "chunk", *literals.Type)
	}
	k.type_ = "chunk"
	extraProperties, err := internal.ExtractExtraProperties(data, *k, "type")
	if err != nil {
		return err
	}
	k.extraProperties = extraProperties
	return nil
}

func (k *KnowledgeBaseChunkEntry) MarshalJSON() ([]byte, error) {
	type embed KnowledgeBaseChunkEntry
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*k),
		Type:  "chunk",
	}
	return json.Marshal(marshaler)
}
