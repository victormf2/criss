package generator_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/victormf2/criss/test/internal/mock/generator"
)

func TestGenerateMocks(t *testing.T) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("failed to recover current file path")
	}
	fixturesDir := filepath.Join(filepath.Dir(currentFile), "fixtures")
	sourceFilename := filepath.Join(fixturesDir, "something.go")

	t.Run("should generate mocks in same package", func(t *testing.T) {
		destinationFilename := filepath.Join(fixturesDir, "something_mock.go")
		t.Cleanup(func() {
			_ = os.Remove(destinationFilename)
		})
		err := generator.GenerateMocks(generator.GenerateMockConfig{
			SourceFilename:      sourceFilename,
			DestinationFilename: destinationFilename,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		expectedContent, err := os.ReadFile(filepath.Join(fixturesDir, "expected_something_mock.go"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		actualContent, err := os.ReadFile(destinationFilename)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		expectedContentStr := string(expectedContent)
		actualContentStr := string(actualContent)

		if expectedContentStr != actualContentStr {
			t.Fatalf("generated file does not match expectations")
		}
	})

	t.Run("should generate mocks in different package", func(t *testing.T) {
		destinationFilename := filepath.Join(fixturesDir, "other_package", "something_mock.go")
		t.Cleanup(func() {
			_ = os.Remove(destinationFilename)
		})
		err := generator.GenerateMocks(generator.GenerateMockConfig{
			SourceFilename:      sourceFilename,
			DestinationFilename: destinationFilename,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		expectedContent, err := os.ReadFile(filepath.Join(fixturesDir, "other_package", "expected_something_mock.go"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		actualContent, err := os.ReadFile(destinationFilename)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		expectedContentStr := string(expectedContent)
		actualContentStr := string(actualContent)

		if expectedContentStr != actualContentStr {
			t.Fatalf("generated file does not match expectations")
		}
	})
}
