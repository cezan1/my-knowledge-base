package document

import (
	"knowledge-base/domain/document"
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type GetDocumentsCommand struct {
	UserID string
}

type GetDocumentsResult struct {
	Documents []DocumentDTO
}

type DocumentDTO struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Size       int64  `json:"size"`
	Path       string `json:"path"`
	Content    string `json:"content"`
	CreatedAt  string `json:"createdAt"`
	ChunkCount int    `json:"chunkCount"`
	TokenCount int    `json:"tokenCount"`
}

type GetDocumentsUseCase struct {
	documentRepository DocumentRepository
}

func NewGetDocumentsUseCase(documentRepository DocumentRepository) *GetDocumentsUseCase {
	return &GetDocumentsUseCase{
		documentRepository: documentRepository,
	}
}

func (uc *GetDocumentsUseCase) Execute(cmd GetDocumentsCommand) (shared.Result[GetDocumentsResult, document.DocumentError], error) {
	docs, err := uc.documentRepository.FindByUserID(user.UserIdFromValue(cmd.UserID))
	if err != nil {
		return shared.Err[GetDocumentsResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	dtoList := make([]DocumentDTO, len(docs))
	for i, doc := range docs {
		content := doc.Content().Value()
		chunkCount := calculateChunkCount(content)
		tokenCount := calculateTokenCount(content)
		
		dtoList[i] = DocumentDTO{
			ID:         doc.ID().Value(),
			Name:       doc.Name().Value(),
			Type:       doc.Type().Value(),
			Size:       doc.Size().Value(),
			Path:       doc.Path().Value(),
			Content:    content,
			CreatedAt:  doc.CreatedAt().String(),
			ChunkCount: chunkCount,
			TokenCount: tokenCount,
		}
	}

	return shared.Ok[GetDocumentsResult, document.DocumentError](GetDocumentsResult{
		Documents: dtoList,
	}), nil
}
