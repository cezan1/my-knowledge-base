package content

import (
	"knowledge-base/application/document"
	domainDoc "knowledge-base/domain/document"
	"knowledge-base/domain/shared"
)

type GenerateSummaryCommand struct {
	DocumentID string
}

type GenerateSummaryResult struct {
	DocumentID string
	Summary    string
}

type GenerateSummaryUseCase struct {
	documentRepository document.DocumentRepository
	contentGenerator   ContentGenerator
}

func NewGenerateSummaryUseCase(documentRepository document.DocumentRepository, contentGenerator ContentGenerator) *GenerateSummaryUseCase {
	return &GenerateSummaryUseCase{
		documentRepository: documentRepository,
		contentGenerator:   contentGenerator,
	}
}

func (uc *GenerateSummaryUseCase) Execute(cmd GenerateSummaryCommand) (shared.Result[GenerateSummaryResult, domainDoc.DocumentError], error) {
	doc, err := uc.documentRepository.FindByID(domainDoc.DocumentIdFromValue(cmd.DocumentID))
	if err != nil {
		return shared.Err[GenerateSummaryResult, domainDoc.DocumentError](&domainDoc.DocumentNotFoundError{}), err
	}

	if doc == nil {
		return shared.Err[GenerateSummaryResult, domainDoc.DocumentError](&domainDoc.DocumentNotFoundError{DocumentID: domainDoc.DocumentIdFromValue(cmd.DocumentID)}), nil
	}

	summary, err := uc.contentGenerator.GenerateSummary(*doc)
	if err != nil {
		return shared.Err[GenerateSummaryResult, domainDoc.DocumentError](&domainDoc.DocumentNotFoundError{}), err
	}

	return shared.Ok[GenerateSummaryResult, domainDoc.DocumentError](GenerateSummaryResult{
		DocumentID: doc.ID().Value(),
		Summary:    summary,
	}), nil
}
