package document

import (
	"knowledge-base/domain/document"
	"knowledge-base/domain/shared"
)

type SearchDocumentsCommand struct {
	UserID string
	Query  string
}

type SearchDocumentsResult struct {
	Documents []DocumentDTO
}

func NewSearchDocumentsUseCase(documentRepository DocumentRepository) *SearchDocumentsUseCase {
	return &SearchDocumentsUseCase{
		documentRepository: documentRepository,
	}
}

type SearchDocumentsUseCase struct {
	documentRepository DocumentRepository
}

func (uc *SearchDocumentsUseCase) Execute(cmd SearchDocumentsCommand) (shared.Result[SearchDocumentsResult, document.DocumentError], error) {
	documents, err := uc.documentRepository.Search(cmd.UserID, cmd.Query)
	if err != nil {
		return shared.Err[SearchDocumentsResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	dtoList := make([]DocumentDTO, 0, len(documents))
	for _, doc := range documents {
		dtoList = append(dtoList, DocumentDTO{
			ID:        doc.ID().Value(),
			Name:      doc.Name().Value(),
			Type:      doc.Type().Value(),
			Size:      doc.Size().String(),
			Path:      doc.Path().Value(),
			Content:   doc.Content().Value(),
			CreatedAt: doc.CreatedAt().String(),
		})
	}

	return shared.Ok[SearchDocumentsResult, document.DocumentError](SearchDocumentsResult{
		Documents: dtoList,
	}), nil
}
