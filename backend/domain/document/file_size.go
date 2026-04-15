package document

import (
	"errors"
	"fmt"
)

var ErrInvalidFileSize = errors.New("file size must be positive")

type FileSize struct {
	value int64
}

func FileSizeFromValue(value int64) (FileSize, error) {
	if value <= 0 {
		return FileSize{}, ErrInvalidFileSize
	}
	return FileSize{value: value}, nil
}

func (s FileSize) Value() int64 {
	return s.value
}

func (s FileSize) String() string {
	if s.value < 1024 {
		return fmt.Sprintf("%d B", s.value)
	} else if s.value < 1024*1024 {
		return fmt.Sprintf("%.2f KB", float64(s.value)/1024)
	} else {
		return fmt.Sprintf("%.2f MB", float64(s.value)/(1024*1024))
	}
}

func (s FileSize) Equals(other FileSize) bool {
	return s.value == other.value
}
