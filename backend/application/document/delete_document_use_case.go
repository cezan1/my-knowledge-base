package document

import (
	"knowledge-base/domain/document"
	"knowledge-base/domain/shared"
)

type DeleteDocumentCommand struct {
	DocumentID string
}

type DeleteDocumentResult struct {
	Success bool
}

type DeleteDocumentUseCase struct {
	documentRepository DocumentRepository
	fileStorage        FileStorage
}

func NewDeleteDocumentUseCase(documentRepository DocumentRepository, fileStorage FileStorage) *DeleteDocumentUseCase {
	return &DeleteDocumentUseCase{
		documentRepository: documentRepository,
		fileStorage:        fileStorage,
	}
}

func (uc *DeleteDocumentUseCase) Execute(cmd DeleteDocumentCommand) (shared.Result[DeleteDocumentResult, document.DocumentError], error) {
	doc, err := uc.documentRepository.FindByID(document.DocumentIdFromValue(cmd.DocumentID))
	if err != nil {
		return shared.Err[DeleteDocumentResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	if doc == nil {
		return shared.Err[DeleteDocumentResult, document.DocumentError](&document.DocumentNotFoundError{DocumentID: document.DocumentIdFromValue(cmd.DocumentID)}), nil
	}

	err = uc.fileStorage.Delete(doc.Path().Value())
	if err != nil {
		return shared.Err[DeleteDocumentResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	err = uc.documentRepository.Delete(document.DocumentIdFromValue(cmd.DocumentID))
	if err != nil {
		return shared.Err[DeleteDocumentResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	return shared.Ok[DeleteDocumentResult, document.DocumentError](DeleteDocumentResult{
		Success: true,
	}), nil
}
