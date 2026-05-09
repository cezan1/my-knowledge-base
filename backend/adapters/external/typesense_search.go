package external

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

type TypesenseSearch struct {
	host     string
	port     string
	apiKey   string
	client   *http.Client
}

func NewTypesenseSearch() *TypesenseSearch {
	return &TypesenseSearch{
		host:   os.Getenv("TYPESENSE_HOST"),
		port:   os.Getenv("TYPESENSE_PORT"),
		apiKey: os.Getenv("TYPESENSE_API_KEY"),
		client: &http.Client{},
	}
}

type SearchResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Size    int64  `json:"size"`
	Path    string `json:"path"`
	Content string `json:"content"`
}

func (s *TypesenseSearch) CreateCollection() error {
	if s.host == "" || s.apiKey == "" {
		return fmt.Errorf("typesense not configured")
	}

	collectionSchema := map[string]interface{}{
		"name": "documents",
		"fields": []map[string]interface{}{
			{"name": "id", "type": "string"},
			{"name": "user_id", "type": "string"},
			{"name": "name", "type": "string"},
			{"name": "type", "type": "string"},
			{"name": "content", "type": "string"},
		},
	}

	jsonData, err := json.Marshal(collectionSchema)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("http://%s:%s/collections", s.host, s.port), bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-TYPESENSE-API-KEY", s.apiKey)
	
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 409 {
		return nil
	}

	if resp.StatusCode != 201 {
		return fmt.Errorf("failed to create collection: %d", resp.StatusCode)
	}
	return nil
}

func (s *TypesenseSearch) IndexDocument(doc SearchResult, userID string) error {
	if s.host == "" || s.apiKey == "" {
		return fmt.Errorf("typesense not configured")
	}

	document := map[string]interface{}{
		"id":       doc.ID,
		"user_id":  userID,
		"name":     doc.Name,
		"type":     doc.Type,
		"content":  doc.Content,
	}

	jsonData, err := json.Marshal(document)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("http://%s:%s/collections/documents/documents", s.host, s.port), bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-TYPESENSE-API-KEY", s.apiKey)
	
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 {
		return fmt.Errorf("failed to index document: %d", resp.StatusCode)
	}
	return nil
}

func (s *TypesenseSearch) Search(userID, query string) ([]SearchResult, error) {
	if s.host == "" || s.apiKey == "" {
		return nil, fmt.Errorf("typesense not configured")
	}

	params := url.Values{}
	params.Add("q", query)
	params.Add("query_by", "content,name")
	params.Add("filter_by", fmt.Sprintf("user_id:%s", userID))
	params.Add("per_page", "20")

	url := fmt.Sprintf("http://%s:%s/collections/documents/documents/search?%s", s.host, s.port, params.Encode())
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-TYPESENSE-API-KEY", s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var results []SearchResult
	if hits, ok := result["hits"].([]interface{}); ok {
		for _, hit := range hits {
			if hitMap, ok := hit.(map[string]interface{}); ok {
				if doc, ok := hitMap["document"].(map[string]interface{}); ok {
					results = append(results, SearchResult{
						ID:      doc["id"].(string),
						Name:    doc["name"].(string),
						Type:    doc["type"].(string),
						Content: doc["content"].(string),
					})
				}
			}
		}
	}

	return results, nil
}

func (s *TypesenseSearch) DeleteDocument(docID string) error {
	if s.host == "" || s.apiKey == "" {
		return fmt.Errorf("typesense not configured")
	}

	req, err := http.NewRequest("DELETE", fmt.Sprintf("http://%s:%s/collections/documents/documents/%s", s.host, s.port, docID), nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-TYPESENSE-API-KEY", s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("failed to delete document: %d", resp.StatusCode)
	}
	return nil
}
