package document

import (
	"errors"
)

var ErrInvalidFilePath = errors.New("file path cannot be empty")

type FilePath struct {
	value string
}

func FilePathFromValue(value string) (FilePath, error) {
	if value == "" {
		return FilePath{}, ErrInvalidFilePath
	}
	return FilePath{value: value}, nil
}

func (p FilePath) Value() string {
	return p.value
}

func (p FilePath) String() string {
	return p.value
}
