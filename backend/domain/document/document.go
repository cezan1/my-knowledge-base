package document

import (
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type Document struct {
	id      DocumentId
	userId  user.UserId
	name    DocumentName
	docType DocumentType
	size    FileSize
	path    FilePath
	content DocumentContent
	source  DocumentSource
	createdAt shared.DateTime
}

type DocumentData struct {
	ID        string
	UserID    string
	Name      string
	Type      string
	Size      int64
	Path      string
	Content   string
	Source    string
	CreatedAt string
}

func DocumentCreate(userId user.UserId, name DocumentName, docType DocumentType,
	size FileSize, path FilePath, content DocumentContent, source DocumentSource) Document {
	return Document{
		id:        DocumentIdGenerate(),
		userId:    userId,
		name:      name,
		docType:   docType,
		size:      size,
		path:      path,
		content:   content,
		source:    source,
		createdAt: shared.DateTimeNow(),
	}
}

func DocumentReconstitute(data DocumentData) (Document, error) {
	name, err := DocumentNameFromValue(data.Name)
	if err != nil {
		return Document{}, err
	}
	docType, err := DocumentTypeFromValue(data.Type)
	if err != nil {
		return Document{}, err
	}
	size, err := FileSizeFromValue(data.Size)
	if err != nil {
		return Document{}, err
	}
	path, err := FilePathFromValue(data.Path)
	if err != nil {
		return Document{}, err
	}
	source := DocumentSourceFromValueOrDefault(data.Source)
	createdAt, err := shared.DateTimeFromString(data.CreatedAt)
	if err != nil {
		return Document{}, err
	}
	return Document{
		id:        DocumentIdFromValue(data.ID),
		userId:    user.UserIdFromValue(data.UserID),
		name:      name,
		docType:   docType,
		size:      size,
		path:      path,
		content:   DocumentContentFromValue(data.Content),
		source:    source,
		createdAt: createdAt,
	}, nil
}

func (d Document) ID() DocumentId {
	return d.id
}

func (d Document) UserID() user.UserId {
	return d.userId
}

func (d Document) Name() DocumentName {
	return d.name
}

func (d Document) Type() DocumentType {
	return d.docType
}

func (d Document) Size() FileSize {
	return d.size
}

func (d Document) Path() FilePath {
	return d.path
}

func (d Document) Content() DocumentContent {
	return d.content
}

func (d Document) Source() DocumentSource {
	return d.source
}

func (d Document) CreatedAt() shared.DateTime {
	return d.createdAt
}

func (d Document) ToData() DocumentData {
	return DocumentData{
		ID:        d.id.Value(),
		UserID:    d.userId.Value(),
		Name:      d.name.Value(),
		Type:      d.docType.Value(),
		Size:      d.size.Value(),
		Path:      d.path.Value(),
		Content:   d.content.Value(),
		Source:    d.source.Value(),
		CreatedAt: d.createdAt.String(),
	}
}
