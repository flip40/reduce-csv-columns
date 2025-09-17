package csv

import (
	"fmt"
	"os"

	"path/filepath"
)

func GetFile(filename string) (*os.File, error) {
	ex, err := os.Executable()
	if err != nil {
		return nil, err
	}
	exPath := filepath.Dir(ex)

	file, err := os.Open(fmt.Sprintf("%s/%s", exPath, filename))
	if err != nil {
		return nil, err
	}

	return file, nil
}

func CloseFile(file *os.File) error {
	if err := file.Close(); err != nil {
		return err
	}
	return nil
}

func CreateFile(filename string) (*os.File, error) {
	ex, err := os.Executable()
	if err != nil {
		return nil, err
	}
	exPath := filepath.Dir(ex)

	file, err := os.Create(fmt.Sprintf("%s/%s", exPath, filename))
	if err != nil {
		return nil, err
	}

	return file, nil
}

func OpenOrCreateFile(filename string) (*os.File, error) {
	ex, err := os.Executable()
	if err != nil {
		return nil, err
	}
	exPath := filepath.Dir(ex)

	file, err := os.OpenFile(fmt.Sprintf("%s/%s", exPath, filename), os.O_CREATE|os.O_RDONLY, 0644)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func OpenAndAppendFile(filename string) (*os.File, error) {
	ex, err := os.Executable()
	if err != nil {
		return nil, err
	}
	exPath := filepath.Dir(ex)

	file, err := os.OpenFile(fmt.Sprintf("%s/%s", exPath, filename), os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return file, nil
}
