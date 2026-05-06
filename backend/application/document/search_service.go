package document

import (
	"knowledge-base/domain/document"
)

type SearchService interface {
	Search(userID string, query string) ([]document.Document, error)
	IndexDocument(doc document.Document) error
	DeleteDocument(docID string) error
}

type MySQLSearchService struct {
	repo DocumentRepository
}

func NewMySQLSearchService(repo DocumentRepository) *MySQLSearchService {
	return &MySQLSearchService{repo: repo}
}

func (s *MySQLSearchService) Search(userID string, query string) ([]document.Document, error) {
	return s.repo.Search(userID, query)
}

func (s *MySQLSearchService) IndexDocument(doc document.Document) error {
	return nil
}

func (s *MySQLSearchService) DeleteDocument(docID string) error {
	return nil
}

type TypesenseSearchService struct {
	repo          DocumentRepository
	typesense     TypesenseAdapter
}

type TypesenseAdapter interface {
	Search(userID, query string) ([]SearchResult, error)
	IndexDocument(doc SearchResult, userID string) error
	DeleteDocument(docID string) error
}

type SearchResult struct {
	ID      string
	Name    string
	Type    string
	Size    int64
	Path    string
	Content string
}

func NewTypesenseSearchService(repo DocumentRepository, adapter TypesenseAdapter) *TypesenseSearchService {
	return &TypesenseSearchService{
		repo:      repo,
		typesense: adapter,
	}
}

func (s *TypesenseSearchService) Search(userID string, query string) ([]document.Document, error) {
	results, err := s.typesense.Search(userID, query)
	if err != nil {
		return s.repo.Search(userID, query)
	}

	var docs []document.Document
	for _, res := range results {
		doc, err := s.repo.FindByID(document.DocumentIdFromValue(res.ID))
		if err != nil || doc == nil {
			continue
		}
		docs = append(docs, *doc)
	}
	return docs, nil
}

func (s *TypesenseSearchService) IndexDocument(doc document.Document) error {
	result := SearchResult{
		ID:      doc.ID().Value(),
		Name:    doc.Name().Value(),
		Type:    doc.Type().Value(),
		Size:    doc.Size().Value(),
		Path:    doc.Path().Value(),
		Content: doc.Content().Value(),
	}
	return s.typesense.IndexDocument(result, doc.UserID().Value())
}

func (s *TypesenseSearchService) DeleteDocument(docID string) error {
	return s.typesense.DeleteDocument(docID)
}
