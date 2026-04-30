package document

import (
	"log"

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
	vectorStore        VectorStore
}

func NewDeleteDocumentUseCase(documentRepository DocumentRepository, fileStorage FileStorage, vectorStore VectorStore) *DeleteDocumentUseCase {
	return &DeleteDocumentUseCase{
		documentRepository: documentRepository,
		fileStorage:        fileStorage,
		vectorStore:        vectorStore,
	}
}

func (uc *DeleteDocumentUseCase) Execute(cmd DeleteDocumentCommand) (shared.Result[DeleteDocumentResult, document.DocumentError], error) {
	log.Printf("[DEBUG] Delete - Finding document by ID: %s", cmd.DocumentID)
	doc, err := uc.documentRepository.FindByID(document.DocumentIdFromValue(cmd.DocumentID))
	if err != nil {
		log.Printf("[ERROR] Delete - Find document error: %v", err)
		return shared.Err[DeleteDocumentResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	if doc == nil {
		log.Printf("[ERROR] Delete - Document not found: %s", cmd.DocumentID)
		return shared.Err[DeleteDocumentResult, document.DocumentError](&document.DocumentNotFoundError{DocumentID: document.DocumentIdFromValue(cmd.DocumentID)}), nil
	}

	log.Printf("[DEBUG] Delete - Deleting file: %s", doc.Path().Value())
	err = uc.fileStorage.Delete(doc.Path().Value())
	if err != nil {
		log.Printf("[WARNING] Delete - File not found or delete error: %v", err)
	}

	log.Printf("[DEBUG] Delete - Deleting vector index: %s", doc.ID().Value())
	err = uc.vectorStore.Delete(doc.ID().Value())
	if err != nil {
		log.Printf("[ERROR] Delete - Delete vector index error: %v", err)
		return shared.Err[DeleteDocumentResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	log.Printf("[DEBUG] Delete - Deleting from database: %s", cmd.DocumentID)
	err = uc.documentRepository.Delete(document.DocumentIdFromValue(cmd.DocumentID))
	if err != nil {
		log.Printf("[ERROR] Delete - Delete database error: %v", err)
		return shared.Err[DeleteDocumentResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	log.Printf("[DEBUG] Delete - Success")
	return shared.Ok[DeleteDocumentResult, document.DocumentError](DeleteDocumentResult{
		Success: true,
	}), nil
}
