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
	ID        string
	Name      string
	Type      string
	Size      string
	Path      string
	Content   string
	CreatedAt string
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
		dtoList[i] = DocumentDTO{
			ID:        doc.ID().Value(),
			Name:      doc.Name().Value(),
			Type:      doc.Type().Value(),
			Size:      doc.Size().String(),
			Path:      doc.Path().Value(),
			CreatedAt: doc.CreatedAt().String(),
		}
	}

	return shared.Ok[GetDocumentsResult, document.DocumentError](GetDocumentsResult{
		Documents: dtoList,
	}), nil
}
