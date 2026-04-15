package document

import (
	"knowledge-base/domain/shared"
	"knowledge-base/domain/user"
)

type DocumentUploaded struct {
	shared.BaseDomainEvent
	DocumentID DocumentId
	UserID     user.UserId
}

func NewDocumentUploaded(documentID DocumentId, userID user.UserId) DocumentUploaded {
	return DocumentUploaded{
		BaseDomainEvent: shared.NewBaseDomainEvent("DocumentUploaded"),
		DocumentID:      documentID,
		UserID:          userID,
	}
}

func (e DocumentUploaded) OccurredAt() shared.DateTime {
	return shared.DateTimeFromTime(e.BaseDomainEvent.OccurredAt())
}

func (e DocumentUploaded) EventType() string {
	return e.BaseDomainEvent.EventType()
}
