package document

import "github.com/google/uuid"

type DocumentId struct {
	value string
}

func DocumentIdGenerate() DocumentId {
	return DocumentId{value: uuid.New().String()}
}

func DocumentIdFromValue(value string) DocumentId {
	return DocumentId{value: value}
}

func (id DocumentId) Value() string {
	return id.value
}

func (id DocumentId) String() string {
	return id.value
}

func (id DocumentId) Equals(other DocumentId) bool {
	return id.value == other.value
}
