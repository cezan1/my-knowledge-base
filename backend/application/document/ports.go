package document

import (
	"knowledge-base/domain/document"
	"knowledge-base/domain/user"
)

type DocumentRepository interface {
	Save(doc document.Document) error
	FindByID(id document.DocumentId) (*document.Document, error)
	FindByUserID(userID user.UserId) ([]document.Document, error)
	Search(userID string, query string) ([]document.Document, error)
	Delete(id document.DocumentId) error
}

type FileStorage interface {
	Save(file FileData) (string, error)
	Delete(path string) error
}

type ContentExtractor interface {
	Extract(filePath string, docType document.DocumentType) (string, error)
}

type FileData struct {
	UserID   string
	FileName string
	Content  []byte
}
