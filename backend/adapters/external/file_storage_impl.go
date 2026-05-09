package external

import (
	"os"
	"path/filepath"

	"knowledge-base/application/document"
)

type FileStorageImpl struct{}

func NewFileStorageImpl() *FileStorageImpl {
	return &FileStorageImpl{}
}

func (f *FileStorageImpl) Save(file document.FileData) (string, error) {
	uploadDir := "./uploads/" + file.UserID + "/files"
	err := os.MkdirAll(uploadDir, os.ModePerm)
	if err != nil {
		return "", err
	}

	filePath := filepath.Join(uploadDir, file.FileName)
	err = os.WriteFile(filePath, file.Content, 0644)
	if err != nil {
		return "", err
	}

	return filePath, nil
}

func (f *FileStorageImpl) Delete(path string) error {
	return os.Remove(path)
}
