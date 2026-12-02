package osvdata

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func WriteZipEntry(dataFilePath string, zipEntryWriter io.Writer) error {
	dataFile, err := os.Open(dataFilePath)
	if err != nil {
		return err
	}

	defer dataFile.Close()

	_, err = io.Copy(zipEntryWriter, dataFile)
	if err != nil {
		return err
	}

	return nil
}

func isExist(path string) bool {
	_, err := os.Stat(path)
	fmt.Printf("error type: %T(%s)\n", err, err)
	wrappedErr := errors.Unwrap(err)
	if errors.Is(wrappedErr, os.ErrNotExist) {
		fmt.Println("wrapped ErrNotExist")
	}
	if pathErr, ok := err.(*fs.PathError); ok {
		cause := pathErr.Unwrap()
		fmt.Printf("wrapped err: %s\n", cause)
		if errors.Is(cause, os.ErrNotExist) {
			fmt.Println("cause ErrNotExist")
		}
	}
	if os.IsNotExist(err) {
		fmt.Println("file not exist")
		return false
	}

	return true
}

func TestDataFeed(t *testing.T) {
	isExist("testdat")
	files, err := filepath.Glob(filepath.Join("testdata", "*.json"))
	if err != nil {
		t.Fatal("glob testdata:", err)
	}

	// archiveDir, err := os.Getwd()
	// if err != nil {
	// 	t.Fatal("current working directory resolution failed:", err)
	// }
	archiveDir := t.TempDir()

	archivePath := filepath.Join(archiveDir, "all.zip")
	archive, err := os.Create(archivePath)
	if err != nil {
		t.Fatal("create archive:", err)
	}
	defer archive.Close()

	zipWriter := zip.NewWriter(archive)
	for _, name := range files {
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}

		zipEntryWriter, err := zipWriter.Create(filepath.Base(name))
		if err != nil {
			t.Fatalf("create zip entry for %s: %v", name, err)
		}

		err = WriteZipEntry(name, zipEntryWriter)
		if err != nil {
			t.Fatal("failed to write zip entry:", err)
		}
	}

	defer func() {
		err := zipWriter.Close()
		if err != nil {
			t.Error("ZIP writer close failed:", err)
		}
	}()
}
