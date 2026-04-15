package content

import (
	"knowledge-base/domain/document"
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

func (uc *GenerateMindMapUseCase) Execute(cmd GenerateMindMapCommand) (shared.Result[GenerateMindMapResult, document.DocumentError], error) {
	doc, err := uc.documentRepository.FindByID(document.DocumentIdFromValue(cmd.DocumentID))
	if err != nil {
		return shared.Err[GenerateMindMapResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	if doc == nil {
		return shared.Err[GenerateMindMapResult, document.DocumentError](&document.DocumentNotFoundError{DocumentID: document.DocumentIdFromValue(cmd.DocumentID)}), nil
	}

	mindMap, err := uc.contentGenerator.GenerateMindMap(*doc)
	if err != nil {
		return shared.Err[GenerateMindMapResult, document.DocumentError](&document.DocumentNotFoundError{}), err
	}

	return shared.Ok[GenerateMindMapResult, document.DocumentError](GenerateMindMapResult{
		DocumentID: doc.ID().Value(),
		MindMap:    mindMap,
	}), nil
}
