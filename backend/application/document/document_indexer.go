package document

import (
	"knowledge-base/domain/document"
)

type DocumentIndexer struct {
	processor       *DocumentProcessor
	embeddingService EmbeddingService
	vectorStore     VectorStore
}

func NewDocumentIndexer(processor *DocumentProcessor, embeddingService EmbeddingService, vectorStore VectorStore) *DocumentIndexer {
	return &DocumentIndexer{
		processor:       processor,
		embeddingService: embeddingService,
		vectorStore:     vectorStore,
	}
}

type IndexResult struct {
	DocumentID string
	ChunkCount int
	Success    bool
	Error      error
}

func (i *DocumentIndexer) IndexDocument(doc document.Document) (*IndexResult, error) {
	content := doc.Content().Value()
	
	chunks, err := i.processor.Process(content, doc.ID().Value())
	if err != nil {
		return nil, err
	}

	for j := range chunks {
		chunks[j].DocumentID = doc.ID().Value()
	}

	err = i.vectorStore.Store(chunks)
	if err != nil {
		return nil, err
	}

	return &IndexResult{
		DocumentID: doc.ID().Value(),
		ChunkCount: len(chunks),
		Success:    true,
	}, nil
}

func (i *DocumentIndexer) Search(query string, topK int) ([]Chunk, error) {
	return i.vectorStore.Search(query, topK)
}

func (i *DocumentIndexer) RemoveDocument(documentID string) error {
	return i.vectorStore.Delete(documentID)
}

func (i *DocumentIndexer) GetDocumentChunks(documentID string) ([]Chunk, error) {
	return i.vectorStore.GetByDocumentID(documentID)
}

type DocumentMetadata struct {
	DocumentID    string
	FileName      string
	FileType      string
	FileSize      int64
	ChunkCount    int
	TokenCount    int
	IndexedAt     string
	Source        string
}

func (i *DocumentIndexer) GetDocumentMetadata(documentID string) (*DocumentMetadata, error) {
	chunks, err := i.vectorStore.GetByDocumentID(documentID)
	if err != nil {
		return nil, err
	}

	tokenCount := 0
	for _, chunk := range chunks {
		tokenCount += len(chunk.Content) / 4
	}

	if len(chunks) == 0 {
		return &DocumentMetadata{
			DocumentID: documentID,
			ChunkCount: 0,
			TokenCount: 0,
		}, nil
	}

	return &DocumentMetadata{
		DocumentID: documentID,
		ChunkCount: len(chunks),
		TokenCount: tokenCount,
	}, nil
}