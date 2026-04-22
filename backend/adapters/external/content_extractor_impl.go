package external

import (
	"io/ioutil"
	"strings"

	"github.com/ledongthuc/pdf"
	"knowledge-base/domain/document"
)

type ContentExtractorImpl struct{}

func NewContentExtractorImpl() *ContentExtractorImpl {
	return &ContentExtractorImpl{}
}

func (e *ContentExtractorImpl) Extract(filePath string, docType document.DocumentType) (string, error) {
	return extractContent(filePath, docType.Value())
}

func extractContent(filePath string, docType string) (string, error) {
	switch strings.ToLower(docType) {
	case "pdf":
		return extractPDFContent(filePath)
	case "md", "markdown":
		return extractMarkdownContent(filePath)
	case "docx":
		return extractDocxContent(filePath)
	case "txt":
		return extractTxtContent(filePath)
	default:
		return extractTxtContent(filePath)
	}
}

func extractPDFContent(filePath string) (string, error) {
	f, r, err := pdf.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	textReader, err := r.GetPlainText()
	if err != nil {
		return "", err
	}

	content, err := ioutil.ReadAll(textReader)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(content)), nil
}

func extractMarkdownContent(filePath string) (string, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func extractDocxContent(filePath string) (string, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return parseDocxContent(data), nil
}

func parseDocxContent(data []byte) string {
	content := string(data)
	var result strings.Builder
	
	inText := false
	for i := 0; i < len(content); i++ {
		if i+4 <= len(content) && content[i:i+4] == "<w:t>" {
			inText = true
			i += 4
			continue
		}
		if i+5 <= len(content) && content[i:i+5] == "</w:t>" {
			inText = false
			i += 5
			continue
		}
		if i+3 <= len(content) && content[i:i+3] == "</w" {
			inText = false
			continue
		}
		if i+3 <= len(content) && content[i:i+3] == "<w:" {
			inText = false
			for i < len(content) && content[i] != '>' {
				i++
			}
			continue
		}
		if inText {
			result.WriteByte(content[i])
		}
	}
	
	return strings.TrimSpace(result.String())
}

func extractTxtContent(filePath string) (string, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}