package document

import (
	"errors"
)

var ErrInvalidDocumentName = errors.New("document name cannot be empty")

type DocumentName struct {
	value string
}

func DocumentNameFromValue(value string) (DocumentName, error) {
	if value == "" {
		return DocumentName{}, ErrInvalidDocumentName
	}
	return DocumentName{value: value}, nil
}

func (n DocumentName) Value() string {
	return n.value
}

func (n DocumentName) String() string {
	return n.value
}
