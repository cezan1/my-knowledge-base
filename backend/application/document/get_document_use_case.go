package document

import (
	"knowledge-base/domain/document"
	"knowledge-base/domain/shared"
)

type GetDocumentCommand struct {
	DocumentID string
}

type GetDocumentResult struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Size      int64  `json:"size"`
	Path      string `json:"path"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
}

type GetDocumentUseCase struct {
	documentRepository DocumentRepository
}

func NewGetDocumentUseCase(documentRepository DocumentRepository) *GetDocumentUseCase {
	return &GetDocumentUseCase{
		documentRepository: documentRepository,
	}
}

func (uc *GetDocumentUseCase) Execute(cmd GetDocumentCommand) (shared.Result[GetDocumentResult, document.DocumentError], error) {
	doc, err := uc.documentRepository.FindByID(document.DocumentIdFromValue(cmd.DocumentID))
	if err != nil {
		return shared.Err[GetDocumentResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	if doc == nil {
		return shared.Err[GetDocumentResult, document.DocumentError](&document.DocumentNotFoundError{DocumentID: document.DocumentIdFromValue(cmd.DocumentID)}), nil
	}

	return shared.Ok[GetDocumentResult, document.DocumentError](GetDocumentResult{
		ID:        doc.ID().Value(),
		Name:      doc.Name().Value(),
		Type:      doc.Type().Value(),
		Size:      doc.Size().Value(),
		Path:      doc.Path().Value(),
		Content:   doc.Content().Value(),
		CreatedAt: doc.CreatedAt().String(),
	}), nil
}
