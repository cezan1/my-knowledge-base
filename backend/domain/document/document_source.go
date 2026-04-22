package document

import "errors"

type DocumentSource struct {
	value string
}

var ErrEmptyDocumentSource = errors.New("document source cannot be empty")

func DocumentSourceFromValue(value string) (DocumentSource, error) {
	if value == "" {
		return DocumentSource{}, ErrEmptyDocumentSource
	}
	return DocumentSource{value: value}, nil
}

func DocumentSourceFromValueOrDefault(value string) DocumentSource {
	if value == "" {
		return DocumentSource{value: "upload"}
	}
	return DocumentSource{value: value}
}

func (d DocumentSource) Value() string {
	return d.value
}