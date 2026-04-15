package content

import (
	"knowledge-base/domain/document"
)

type ContentGenerator interface {
	GenerateSummary(document document.Document) (string, error)
	GenerateMindMap(document document.Document) (MindMapData, error)
}

type MindMapData struct {
	Title string                 `json:"title"`
	Nodes []MindMapNode          `json:"nodes"`
}

type MindMapNode struct {
	ID       string         `json:"id"`
	Label    string         `json:"label"`
	Children []MindMapNode  `json:"children,omitempty"`
}
