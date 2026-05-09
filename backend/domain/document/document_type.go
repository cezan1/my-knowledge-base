package document

import (
	"errors"
	"strings"
)

var ErrInvalidDocumentType = errors.New("invalid document type")

var validDocumentTypes = map[string]bool{
	"pdf":       true,
	"md":        true,
	"markdown":  true,
	"docx":      true,
	"txt":       true,
}

type DocumentType struct {
	value string
}

func DocumentTypeFromValue(value string) (DocumentType, error) {
	normalized := strings.ToLower(value)
	if !validDocumentTypes[normalized] {
		return DocumentType{}, ErrInvalidDocumentType
	}
	return DocumentType{value: normalized}, nil
}

func (t DocumentType) Value() string {
	return t.value
}

func (t DocumentType) String() string {
	return t.value
}

func (t DocumentType) Equals(other DocumentType) bool {
	return t.value == other.value
}
