package document

import (
	"knowledge-base/domain/document"
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type UploadDocumentCommand struct {
	UserID    string
	FileName  string
	FileType  string
	FileSize  int64
	FilePath  string
	Content   string
	Source    string
}

type UploadDocumentResult struct {
	DocumentID string
	Name       string
}

type UploadDocumentUseCase struct {
	documentRepository DocumentRepository
	fileStorage        FileStorage
	contentExtractor   ContentExtractor
	eventPublisher     shared.DomainEventPublisher
}

func NewUploadDocumentUseCase(
	documentRepository DocumentRepository,
	fileStorage FileStorage,
	contentExtractor ContentExtractor,
	eventPublisher shared.DomainEventPublisher,
) *UploadDocumentUseCase {
	return &UploadDocumentUseCase{
		documentRepository: documentRepository,
		fileStorage:        fileStorage,
		contentExtractor:   contentExtractor,
		eventPublisher:     eventPublisher,
	}
}

func (uc *UploadDocumentUseCase) Execute(cmd UploadDocumentCommand) (shared.Result[UploadDocumentResult, document.DocumentError], error) {
	docType, err := document.DocumentTypeFromValue(cmd.FileType)
	if err != nil {
		return shared.Err[UploadDocumentResult, document.DocumentError](&document.UnsupportedFileTypeError{Type: cmd.FileType}), nil
	}

	name, err := document.DocumentNameFromValue(cmd.FileName)
	if err != nil {
		return shared.Err[UploadDocumentResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	size, err := document.FileSizeFromValue(cmd.FileSize)
	if err != nil {
		return shared.Err[UploadDocumentResult, document.DocumentError](&document.FileTooLargeError{}), err
	}

	path, err := document.FilePathFromValue(cmd.FilePath)
	if err != nil {
		return shared.Err[UploadDocumentResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	source := document.DocumentSourceFromValueOrDefault(cmd.Source)

	newDoc := document.DocumentCreate(
		user.UserIdFromValue(cmd.UserID),
		name,
		docType,
		size,
		path,
		document.DocumentContentFromValue(cmd.Content),
		source,
	)

	err = uc.documentRepository.Save(newDoc)
	if err != nil {
		return shared.Err[UploadDocumentResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	return shared.Ok[UploadDocumentResult, document.DocumentError](UploadDocumentResult{
		DocumentID: newDoc.ID().Value(),
		Name:       newDoc.Name().Value(),
	}), nil
}