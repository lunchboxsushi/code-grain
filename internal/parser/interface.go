package parser

import (
	"code-grain/internal/model"
	"go/token"
	"path/filepath"
	"strings"
)

// Parser defines the interface for language-specific parsers
type Parser interface {
	// ParseFile parses a single file and returns function information
	ParseFile(filePath, relPath string) ([]model.Function, *model.File, error)

	// GetSupportedExtensions returns the file extensions this parser supports
	GetSupportedExtensions() []string

	// GetLanguageName returns the human-readable name of the language
	GetLanguageName() string
}

// BaseParser provides common functionality for all parsers
type BaseParser struct {
	fset         *token.FileSet
	includeTests bool
}

func NewBaseParser(includeTests bool) *BaseParser {
	return &BaseParser{
		fset:         token.NewFileSet(),
		includeTests: includeTests,
	}
}

// ShouldSkipFile determines if a file should be skipped based on common rules
func (bp *BaseParser) ShouldSkipFile(filePath string) bool {
	// Skip test files unless explicitly included
	if !bp.includeTests && isTestFile(filePath) {
		return true
	}

	// Skip common directories
	dir := filepath.Base(filepath.Dir(filePath))
	if dir == ".git" || dir == "vendor" || dir == "node_modules" {
		return true
	}

	return false
}

// isTestFile checks if a file is a test file based on common patterns
func isTestFile(filePath string) bool {
	base := filepath.Base(filePath)
	return strings.Contains(base, "_test.") ||
		strings.Contains(base, ".test.") ||
		strings.Contains(base, ".spec.")
}
