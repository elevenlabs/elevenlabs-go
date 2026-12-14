package types

import (
	"encoding/json"
	"fmt"
	"github.com/elevenlabs/elevenlabs-go/internal"
	"github.com/elevenlabs/elevenlabs-go/internal/unmarshal"
)

type KnowledgeBaseDocumentEntry struct {
	type_      string
	DocumentId string `json:"document_id" xml:"document_id" required:"true"`
	Content    string `json:"content" xml:"content" required:"true"`
	// Whether the document was cut to the configured character limit.
	Truncated       *bool `json:"truncated,omitempty" xml:"truncated,omitempty"`
	extraProperties map[string]interface{}
}

func (k *KnowledgeBaseDocumentEntry) GetDocumentId() (value string) {
	if k == nil {
		return
	}
	return k.DocumentId
}

func (k *KnowledgeBaseDocumentEntry) GetContent() (value string) {
	if k == nil {
		return
	}
	return k.Content
}

func (k *KnowledgeBaseDocumentEntry) GetTruncated() (value *bool) {
	if k == nil {
		return
	}
	return k.Truncated
}

func (k *KnowledgeBaseDocumentEntry) SetDocumentId(documentId string) {
	k.DocumentId = documentId
}

func (k *KnowledgeBaseDocumentEntry) SetContent(content string) {
	k.Content = content
}

func (k *KnowledgeBaseDocumentEntry) SetTruncated(truncated *bool) {
	k.Truncated = truncated
}

func (k *KnowledgeBaseDocumentEntry) Type() string {
	return k.type_
}

func (k *KnowledgeBaseDocumentEntry) GetExtraProperties() map[string]interface{} {
	if k == nil {
		return nil
	}
	return k.extraProperties
}

func (k KnowledgeBaseDocumentEntry) String() string {
	jsonData, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return "error converting struct: KnowledgeBaseDocumentEntry to string"
	}
	return string(jsonData)
}

func (k *KnowledgeBaseDocumentEntry) UnmarshalJSON(data []byte) error {
	if err := unmarshal.ValidateRequiredJSONKeys(data, k); err != nil {
		return err
	}
	type alias KnowledgeBaseDocumentEntry
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*k = KnowledgeBaseDocumentEntry(tmp)
	var literals struct {
		Type *string `json:"type"`
	}
	if err := json.Unmarshal(data, &literals); err != nil {
		return err
	}
	if literals.Type != nil && *literals.Type != "document" {
		return fmt.Errorf("unexpected value for literal on type %T; expected %v got %v", k, "document", *literals.Type)
	}
	k.type_ = "document"
	extraProperties, err := internal.ExtractExtraProperties(data, *k, "type")
	if err != nil {
		return err
	}
	k.extraProperties = extraProperties
	return nil
}

func (k *KnowledgeBaseDocumentEntry) MarshalJSON() ([]byte, error) {
	type embed KnowledgeBaseDocumentEntry
	var marshaler = struct {
		embed
		Type string `json:"type"`
	}{
		embed: embed(*k),
		Type:  "document",
	}
	return json.Marshal(marshaler)
}
