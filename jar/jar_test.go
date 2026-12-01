package jar

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const (
	VendorSuffix = "-axiom"
)

func GetTomeeHome() (string, error) {
	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", nil
	}
	return filepath.Join(userHome, "Applications", "lcat8", "lib"), nil
}

func TestJar(t *testing.T) {
	tomeeHome, err := GetTomeeHome()
	if err != nil {
		t.Fatal("failed to find tomee home:", err)
	}
	jarPath := filepath.Join(tomeeHome, "tomcat-api.jar")
	err = New(jarPath)
	if err != nil {
		t.Error("failed to read jar:", err)
	}
}

func createJar(contentPath string, jarPath string) error {
	jarFile, err := os.Create(jarPath)
	if err != nil {
		return err
	}
	defer jarFile.Close()

	jarFileWriter := zip.NewWriter(jarFile)
	defer jarFileWriter.Close()

	contentRoot, err := os.OpenRoot(contentPath)
	if err != nil {
		return err
	}
	defer contentRoot.Close()

	err = jarFileWriter.AddFS(contentRoot.FS())
	if err != nil {
		return err
	}

	return nil
}

func TestCreateJar(t *testing.T) {
	jarContentPath := filepath.Join("testdata", "vendor-jar")
	fmt.Printf("JAR content path: %s\n", jarContentPath)

	jarPath := filepath.Join(t.TempDir(), filepath.Base(jarContentPath)) + ".jar"
	fmt.Printf("JAR path: %s\n", jarPath)

	err := createJar(jarContentPath, jarPath)
	if err != nil {
		t.Fatal("JAR creation failed:", err)
	}
}

func TestHasSuffix(t *testing.T) {
	tomeeHome, err := GetTomeeHome()
	if err != nil {
		t.Fatal("failed to find tomee home:", err)
	}

	jarWithSuffixPath := filepath.Join(tomeeHome, "geronimo-transaction-3.1.5-7-axiom.jar")
	hasSuffix := HasSuffix(jarWithSuffixPath, VendorSuffix)
	if !hasSuffix {
		t.Error("has suffix")
	}

	jarWithoutSuffixPath := filepath.Join(tomeeHome, "tomcat-api.jar")
	hasSuffix = HasSuffix(jarWithoutSuffixPath, VendorSuffix)
	if hasSuffix {
		t.Error("doesn't have suffix")
	}
}
