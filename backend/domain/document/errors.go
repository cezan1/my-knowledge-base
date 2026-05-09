package document

import (
	"fmt"
)

type DocumentError interface {
	error
	ErrorType() string
}

type DocumentNotFoundError struct {
	DocumentID DocumentId
}

func (e *DocumentNotFoundError) Error() string {
	return fmt.Sprintf("document not found: %s", e.DocumentID.Value())
}

func (e *DocumentNotFoundError) ErrorType() string {
	return "DocumentNotFoundError"
}

type UnsupportedFileTypeError struct {
	Type string
}

func (e *UnsupportedFileTypeError) Error() string {
	return fmt.Sprintf("unsupported file type: %s", e.Type)
}

func (e *UnsupportedFileTypeError) ErrorType() string {
	return "UnsupportedFileTypeError"
}

type FileTooLargeError struct {
	MaxSize     FileSize
	ActualSize  FileSize
}

func (e *FileTooLargeError) Error() string {
	return fmt.Sprintf("file too large: max %s, got %s", e.MaxSize.String(), e.ActualSize.String())
}

func (e *FileTooLargeError) ErrorType() string {
	return "FileTooLargeError"
}

type InvalidDocumentNameError struct{}

func (e *InvalidDocumentNameError) Error() string {
	return "document name cannot be empty"
}

func (e *InvalidDocumentNameError) ErrorType() string {
	return "InvalidDocumentNameError"
}

type InvalidFilePathError struct{}

func (e *InvalidFilePathError) Error() string {
	return "file path cannot be empty"
}

func (e *InvalidFilePathError) ErrorType() string {
	return "InvalidFilePathError"
}

type InvalidFileSizeError struct{}

func (e *InvalidFileSizeError) Error() string {
	return "file size must be positive"
}

func (e *InvalidFileSizeError) ErrorType() string {
	return "InvalidFileSizeError"
}
