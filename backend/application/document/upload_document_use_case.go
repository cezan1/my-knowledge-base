package document

import (
	"knowledge-base/domain/document"
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type UploadDocumentCommand struct {
	UserID   string
	FileName string
	FileType string
	FileSize int64
	FilePath string
	Content  string
	Source   string
}

type UploadDocumentResult struct {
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

func calculateChunkCount(content string) int {
	chunkSize := 500
	length := len(content)
	if length == 0 {
		return 0
	}
	chunks := length / chunkSize
	if length%chunkSize != 0 {
		chunks++
	}
	return chunks
}

func calculateTokenCount(content string) int {
	return len(content) / 4
}

func (uc *UploadDocumentUseCase) Execute(cmd UploadDocumentCommand) (shared.Result[UploadDocumentResult, document.DocumentError], error) {
	docType, err := document.DocumentTypeFromValue(cmd.FileType)
	if err != nil {
		return shared.Err[UploadDocumentResult, document.DocumentError](&document.UnsupportedFileTypeError{Type: cmd.FileType}), nil
	}

	name, err := document.DocumentNameFromValue(cmd.FileName)
	if err != nil {
		return shared.Err[UploadDocumentResult, document.DocumentError](&document.InvalidDocumentNameError{}), err
	}

	size, err := document.FileSizeFromValue(cmd.FileSize)
	if err != nil {
		return shared.Err[UploadDocumentResult, document.DocumentError](&document.InvalidFileSizeError{}), err
	}

	path, err := document.FilePathFromValue(cmd.FilePath)
	if err != nil {
		return shared.Err[UploadDocumentResult, document.DocumentError](&document.InvalidFilePathError{}), err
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

	chunkCount := calculateChunkCount(cmd.Content)
	tokenCount := calculateTokenCount(cmd.Content)

	return shared.Ok[UploadDocumentResult, document.DocumentError](UploadDocumentResult{
		ID:         newDoc.ID().Value(),
		Name:       newDoc.Name().Value(),
		Type:       newDoc.Type().Value(),
		Size:       newDoc.Size().Value(),
		Path:       newDoc.Path().Value(),
		Content:    newDoc.Content().Value(),
		CreatedAt:  newDoc.CreatedAt().String(),
		ChunkCount: chunkCount,
		TokenCount: tokenCount,
	}), nil
}
