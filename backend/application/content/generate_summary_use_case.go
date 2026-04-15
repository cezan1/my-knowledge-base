package content

import (
	"knowledge-base/domain/document"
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

func (uc *GenerateSummaryUseCase) Execute(cmd GenerateSummaryCommand) (shared.Result[GenerateSummaryResult, document.DocumentError], error) {
	doc, err := uc.documentRepository.FindByID(document.DocumentIdFromValue(cmd.DocumentID))
	if err != nil {
		return shared.Err[GenerateSummaryResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	if doc == nil {
		return shared.Err[GenerateSummaryResult, document.DocumentError](&document.DocumentNotFoundError{DocumentID: document.DocumentIdFromValue(cmd.DocumentID)}), nil
	}

	summary, err := uc.contentGenerator.GenerateSummary(*doc)
	if err != nil {
		return shared.Err[GenerateSummaryResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	return shared.Ok[GenerateSummaryResult, document.DocumentError](GenerateSummaryResult{
		DocumentID: doc.ID().Value(),
		Summary:    summary,
	}), nil
}
