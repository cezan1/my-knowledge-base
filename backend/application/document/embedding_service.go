package document

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
)

type EmbeddingService interface {
	GenerateEmbedding(text string) ([]float64, error)
	GenerateEmbeddings(texts []string) ([][]float64, error)
}

type OpenAIEmbeddingService struct {
	apiKey    string
	model     string
	apiBase   string
}

func NewOpenAIEmbeddingService() *OpenAIEmbeddingService {
	return &OpenAIEmbeddingService{
		apiKey:  os.Getenv("OPENAI_API_KEY"),
		model:   "text-embedding-3-small",
		apiBase: "https://api.openai.com/v1/embeddings",
	}
}

func (s *OpenAIEmbeddingService) GenerateEmbedding(text string) ([]float64, error) {
	embeddings, err := s.GenerateEmbeddings([]string{text})
	if err != nil {
		return nil, err
	}
	if len(embeddings) > 0 {
		return embeddings[0], nil
	}
	return nil, fmt.Errorf("no embedding generated")
}

func (s *OpenAIEmbeddingService) GenerateEmbeddings(texts []string) ([][]float64, error) {
	if s.apiKey == "" {
		return s.generateMockEmbeddings(texts)
	}

	requestBody := map[string]interface{}{
		"model": s.model,
		"input": texts,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", s.apiBase, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	var embeddings [][]float64
	for _, item := range response.Data {
		embeddings = append(embeddings, item.Embedding)
	}

	return embeddings, nil
}

func (s *OpenAIEmbeddingService) generateMockEmbeddings(texts []string) ([][]float64, error) {
	var embeddings [][]float64
	for _, text := range texts {
		hash := 0
		for _, c := range text {
			hash = int(c) + (hash << 6) + (hash << 16) - hash
		}
		embedding := make([]float64, 384)
		for i := range embedding {
			embedding[i] = float64((hash+i)*137) / float64(1000000)
		}
		embeddings = append(embeddings, embedding)
	}
	return embeddings, nil
}

type SentenceTransformerService struct {
	apiBase string
}

func NewSentenceTransformerService() *SentenceTransformerService {
	return &SentenceTransformerService{
		apiBase: os.Getenv("EMBEDDING_API_URL"),
	}
}

func (s *SentenceTransformerService) GenerateEmbedding(text string) ([]float64, error) {
	embeddings, err := s.GenerateEmbeddings([]string{text})
	if err != nil {
		return nil, err
	}
	if len(embeddings) > 0 {
		return embeddings[0], nil
	}
	return nil, fmt.Errorf("no embedding generated")
}

func (s *SentenceTransformerService) GenerateEmbeddings(texts []string) ([][]float64, error) {
	if s.apiBase == "" {
		s.apiBase = "http://localhost:8000/embed"
	}

	requestBody := map[string]interface{}{
		"texts": texts,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(s.apiBase, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var embeddings [][]float64
	if err := json.Unmarshal(body, &embeddings); err != nil {
		return nil, err
	}

	return embeddings, nil
}