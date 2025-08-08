package analyzer

import (
	"os"
	"path/filepath"
	"testing"

	"code-grain/internal/model"
)

func TestAnalyzer_Analyze(t *testing.T) {
	// Create a temporary test directory with some Go files
	testDir := t.TempDir()

	// Create a simple Go file for testing
	testFile := filepath.Join(testDir, "test.go")
	err := os.WriteFile(testFile, []byte(`
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}

func helper() {
	if true {
		fmt.Println("Helper function")
	}
}
`), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	analyzer := NewAnalyzerWithTests()
	codebase, err := analyzer.Analyze(testDir, false)
	if err != nil {
		t.Fatalf("Analysis failed: %v", err)
	}

	// Basic validation
	if codebase.Path != testDir {
		t.Errorf("Expected path %s, got %s", testDir, codebase.Path)
	}

	if len(codebase.Files) == 0 {
		t.Error("Expected at least one file to be analyzed")
	}

	if len(codebase.Functions) == 0 {
		t.Error("Expected at least one function to be found")
	}

	if codebase.Metadata.TotalFiles == 0 {
		t.Error("Expected total files to be greater than 0")
	}

	if codebase.Metadata.TotalFunctions == 0 {
		t.Error("Expected total functions to be greater than 0")
	}

	// Check that we found the expected functions
	foundMain := false
	foundHelper := false
	for _, fn := range codebase.Functions {
		if fn.Name == "main" {
			foundMain = true
		}
		if fn.Name == "helper" {
			foundHelper = true
		}
	}

	if !foundMain {
		t.Error("Expected to find 'main' function")
	}

	if !foundHelper {
		t.Error("Expected to find 'helper' function")
	}
}

func TestAnalyzer_SaveResults(t *testing.T) {
	analyzer := NewAnalyzer()

	// Create a minimal codebase for testing
	codebase := &model.Codebase{
		Path: "/test/path",
		Metadata: model.Metadata{
			TotalFiles:     1,
			TotalFunctions: 2,
			TotalLines:     10,
		},
	}

	outputFile := filepath.Join(t.TempDir(), "test_output.json")
	err := analyzer.SaveResults(codebase, outputFile)
	if err != nil {
		t.Fatalf("Failed to save results: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Error("Expected output file to be created")
	}
}
