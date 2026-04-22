package content

import (
	"knowledge-base/application/document"
	domainDoc "knowledge-base/domain/document"
	"knowledge-base/domain/shared"
)

type GenerateMindMapCommand struct {
	DocumentID string
}

type GenerateMindMapResult struct {
	DocumentID string
	MindMap    MindMapData
}

type GenerateMindMapUseCase struct {
	documentRepository document.DocumentRepository
	contentGenerator   ContentGenerator
}

func NewGenerateMindMapUseCase(documentRepository document.DocumentRepository, contentGenerator ContentGenerator) *GenerateMindMapUseCase {
	return &GenerateMindMapUseCase{
		documentRepository: documentRepository,
		contentGenerator:   contentGenerator,
	}
}

func (uc *GenerateMindMapUseCase) Execute(cmd GenerateMindMapCommand) (shared.Result[GenerateMindMapResult, domainDoc.DocumentError], error) {
	doc, err := uc.documentRepository.FindByID(domainDoc.DocumentIdFromValue(cmd.DocumentID))
	if err != nil {
		return shared.Err[GenerateMindMapResult, domainDoc.DocumentError](&domainDoc.DocumentNotFoundError{}), err
	}

	if doc == nil {
		return shared.Err[GenerateMindMapResult, domainDoc.DocumentError](&domainDoc.DocumentNotFoundError{DocumentID: domainDoc.DocumentIdFromValue(cmd.DocumentID)}), nil
	}

	mindMap, err := uc.contentGenerator.GenerateMindMap(*doc)
	if err != nil {
		return shared.Err[GenerateMindMapResult, domainDoc.DocumentError](&domainDoc.DocumentNotFoundError{}), err
	}

	return shared.Ok[GenerateMindMapResult, domainDoc.DocumentError](GenerateMindMapResult{
		DocumentID: doc.ID().Value(),
		MindMap:    mindMap,
	}), nil
}
