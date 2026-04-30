package document

import (
	"strings"
	"unicode/utf8"
)

type DocumentProcessor struct {
	chunkSize      int
	chunkOverlap   int
	maxTokens      int
}

func NewDocumentProcessor(chunkSize, chunkOverlap int) *DocumentProcessor {
	return &DocumentProcessor{
		chunkSize:    chunkSize,
		chunkOverlap: chunkOverlap,
		maxTokens:    4096,
	}
}

type Chunk struct {
	ID          string
	DocumentID  string
	Content     string
	StartPos    int
	EndPos      int
	PageNumber  int
	Embedding   []float64
}

func (p *DocumentProcessor) Process(content string, documentID string) ([]Chunk, error) {
	return p.SemanticChunk(content, documentID)
}

func (p *DocumentProcessor) SemanticChunk(content string, documentID string) ([]Chunk, error) {
	var chunks []Chunk
	paragraphs := p.splitIntoParagraphs(content)
	
	currentChunk := ""
	currentStart := 0
	chunkIndex := 0
	
	for _, paragraph := range paragraphs {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" {
			continue
		}
		
		proposedChunk := currentChunk
		if currentChunk != "" {
			proposedChunk += "\n\n"
		}
		proposedChunk += paragraph
		
		if utf8.RuneCountInString(proposedChunk) <= p.chunkSize || currentChunk == "" {
			currentChunk = proposedChunk
		} else {
			if currentChunk != "" {
				chunks = append(chunks, Chunk{
					ID:         documentID + "-chunk-" + string(rune('A'+chunkIndex)),
					DocumentID: documentID,
					Content:    currentChunk,
					StartPos:   currentStart,
					EndPos:     currentStart + utf8.RuneCountInString(currentChunk),
					PageNumber: p.detectPage(currentChunk),
				})
				chunkIndex++
			}
			
			if p.chunkOverlap > 0 && currentChunk != "" {
				overlapText := p.getOverlapText(currentChunk)
				currentChunk = overlapText + "\n\n" + paragraph
			} else {
				currentChunk = paragraph
			}
			currentStart = p.findPosition(content, currentChunk)
		}
	}
	
	if currentChunk != "" {
		chunks = append(chunks, Chunk{
			ID:         documentID + "-chunk-" + string(rune('A'+chunkIndex)),
			DocumentID: documentID,
			Content:    currentChunk,
			StartPos:   currentStart,
			EndPos:     currentStart + utf8.RuneCountInString(currentChunk),
			PageNumber: p.detectPage(currentChunk),
		})
	}
	
	return chunks, nil
}

func (p *DocumentProcessor) splitIntoParagraphs(content string) []string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	
	paragraphs := strings.Split(content, "\n\n")
	var cleaned []string
	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if p != "" {
			cleaned = append(cleaned, p)
		}
	}
	return cleaned
}

func (p *DocumentProcessor) getOverlapText(text string) string {
	runes := []rune(text)
	if len(runes) <= p.chunkOverlap {
		return text
	}
	return string(runes[len(runes)-p.chunkOverlap:])
}

func (p *DocumentProcessor) findPosition(content, substring string) int {
	return strings.Index(content, substring)
}

func (p *DocumentProcessor) detectPage(content string) int {
	return 1
}

func (p *DocumentProcessor) FixedSizeChunk(content string, documentID string) ([]Chunk, error) {
	var chunks []Chunk
	runes := []rune(content)
	totalLength := len(runes)
	start := 0
	chunkIndex := 0
	
	for start < totalLength {
		end := start + p.chunkSize
		if end > totalLength {
			end = totalLength
		}
		
		chunkContent := string(runes[start:end])
		
		if end < totalLength && !p.isSentenceEnd(chunkContent) {
			end = p.findSentenceBoundary(runes, end)
			chunkContent = string(runes[start:end])
		}
		
		chunks = append(chunks, Chunk{
			ID:         documentID + "-chunk-" + string(rune('A'+chunkIndex)),
			DocumentID: documentID,
			Content:    chunkContent,
			StartPos:   start,
			EndPos:     end,
			PageNumber: p.detectPage(chunkContent),
		})
		
		chunkIndex++
		start = end - p.chunkOverlap
		if start < 0 {
			start = 0
		}
	}
	
	return chunks, nil
}

func (p *DocumentProcessor) isSentenceEnd(text string) bool {
	if text == "" {
		return false
	}
	runes := []rune(text)
	lastChar := runes[len(runes)-1]
	return lastChar == '.' || lastChar == '!' || lastChar == '?' || lastChar == '。' || lastChar == '！' || lastChar == '？'
}

func (p *DocumentProcessor) findSentenceBoundary(runes []rune, start int) int {
	for i := start; i < len(runes); i++ {
		c := runes[i]
		if c == '.' || c == '!' || c == '?' || c == '。' || c == '！' || c == '？' {
			return i + 1
		}
	}
	return len(runes)
}