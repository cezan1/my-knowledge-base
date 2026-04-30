package document

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type VectorStore interface {
	Store(chunks []Chunk) error
	Search(query string, topK int) ([]Chunk, error)
	Delete(documentID string) error
	GetByDocumentID(documentID string) ([]Chunk, error)
}

type MemoryVectorStore struct {
	chunks    []Chunk
	embeddingService EmbeddingService
}

func NewMemoryVectorStore(embeddingService EmbeddingService) *MemoryVectorStore {
	return &MemoryVectorStore{
		chunks:           make([]Chunk, 0),
		embeddingService: embeddingService,
	}
}

func (s *MemoryVectorStore) Store(chunks []Chunk) error {
	texts := make([]string, len(chunks))
	for i, chunk := range chunks {
		texts[i] = chunk.Content
	}

	embeddings, err := s.embeddingService.GenerateEmbeddings(texts)
	if err != nil {
		return err
	}

	for i := range chunks {
		chunks[i].Embedding = embeddings[i]
		s.chunks = append(s.chunks, chunks[i])
	}

	return nil
}

func (s *MemoryVectorStore) Search(query string, topK int) ([]Chunk, error) {
	queryEmbedding, err := s.embeddingService.GenerateEmbedding(query)
	if err != nil {
		return nil, err
	}

	type scoredChunk struct {
		chunk  Chunk
		score  float64
	}

	var scored []scoredChunk
	for _, chunk := range s.chunks {
		score := cosineSimilarity(queryEmbedding, chunk.Embedding)
		scored = append(scored, scoredChunk{chunk: chunk, score: score})
	}

	for i := 0; i < len(scored)-1; i++ {
		for j := i + 1; j < len(scored); j++ {
			if scored[j].score > scored[i].score {
				scored[i], scored[j] = scored[j], scored[i]
			}
		}
	}

	var results []Chunk
	for i, sc := range scored {
		if i >= topK {
			break
		}
		results = append(results, sc.chunk)
	}

	return results, nil
}

func (s *MemoryVectorStore) Delete(documentID string) error {
	var filtered []Chunk
	for _, chunk := range s.chunks {
		if chunk.DocumentID != documentID {
			filtered = append(filtered, chunk)
		}
	}
	s.chunks = filtered
	return nil
}

func (s *MemoryVectorStore) GetByDocumentID(documentID string) ([]Chunk, error) {
	var results []Chunk
	for _, chunk := range s.chunks {
		if chunk.DocumentID == documentID {
			results = append(results, chunk)
		}
	}
	return results, nil
}

func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}

	dotProduct := 0.0
	normA := 0.0
	normB := 0.0

	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (sqrt(normA) * sqrt(normB))
}

func sqrt(x float64) float64 {
	if x == 0 {
		return 0
	}
	z := (x + 1) / 2
	for i := 0; i < 10; i++ {
		z -= (z*z - x) / (2 * z)
	}
	return z
}

type FileVectorStore struct {
	basePath         string
	embeddingService EmbeddingService
}

func NewFileVectorStore(basePath string, embeddingService EmbeddingService) *FileVectorStore {
	os.MkdirAll(basePath, os.ModePerm)
	return &FileVectorStore{
		basePath:         basePath,
		embeddingService: embeddingService,
	}
}

func (s *FileVectorStore) Store(chunks []Chunk) error {
	texts := make([]string, len(chunks))
	for i, chunk := range chunks {
		texts[i] = chunk.Content
	}

	embeddings, err := s.embeddingService.GenerateEmbeddings(texts)
	if err != nil {
		return err
	}

	for i := range chunks {
		chunks[i].Embedding = embeddings[i]
	}

	filePath := filepath.Join(s.basePath, "chunks.json")
	data, err := json.Marshal(chunks)
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

func (s *FileVectorStore) Search(query string, topK int) ([]Chunk, error) {
	queryEmbedding, err := s.embeddingService.GenerateEmbedding(query)
	if err != nil {
		return nil, err
	}

	chunks, err := s.loadChunks()
	if err != nil {
		return nil, err
	}

	type scoredChunk struct {
		chunk Chunk
		score float64
	}

	var scored []scoredChunk
	for _, chunk := range chunks {
		score := cosineSimilarity(queryEmbedding, chunk.Embedding)
		scored = append(scored, scoredChunk{chunk: chunk, score: score})
	}

	for i := 0; i < len(scored)-1; i++ {
		for j := i + 1; j < len(scored); j++ {
			if scored[j].score > scored[i].score {
				scored[i], scored[j] = scored[j], scored[i]
			}
		}
	}

	var results []Chunk
	for i, sc := range scored {
		if i >= topK {
			break
		}
		results = append(results, sc.chunk)
	}

	return results, nil
}

func (s *FileVectorStore) Delete(documentID string) error {
	chunks, err := s.loadChunks()
	if err != nil {
		return err
	}

	var filtered []Chunk
	for _, chunk := range chunks {
		if chunk.DocumentID != documentID {
			filtered = append(filtered, chunk)
		}
	}

	filePath := filepath.Join(s.basePath, "chunks.json")
	data, err := json.Marshal(filtered)
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

func (s *FileVectorStore) GetByDocumentID(documentID string) ([]Chunk, error) {
	chunks, err := s.loadChunks()
	if err != nil {
		return nil, err
	}

	var results []Chunk
	for _, chunk := range chunks {
		if chunk.DocumentID == documentID {
			results = append(results, chunk)
		}
	}
	return results, nil
}

func (s *FileVectorStore) loadChunks() ([]Chunk, error) {
	filePath := filepath.Join(s.basePath, "chunks.json")
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Chunk{}, nil
		}
		return nil, err
	}

	var chunks []Chunk
	if err := json.Unmarshal(data, &chunks); err != nil {
		return nil, err
	}

	return chunks, nil
}