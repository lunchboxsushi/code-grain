package parser

import (
	"os"
	"path/filepath"
	"strings"

	"code-grain/internal/model"
)

// Manager handles parsing for multiple languages
type Manager struct {
	parsers      map[string]Parser
	includeTests bool
}

// NewManager creates a new parser manager with support for multiple languages
func NewManager(includeTests bool) *Manager {
	manager := &Manager{
		parsers:      make(map[string]Parser),
		includeTests: includeTests,
	}

	// Register default parsers
	manager.RegisterParser(NewGoParser(includeTests))
	manager.RegisterParser(NewJavaScriptParser(includeTests))
	manager.RegisterParser(NewTypeScriptParser(includeTests))

	return manager
}

// RegisterParser adds a new language parser
func (m *Manager) RegisterParser(parser Parser) {
	for _, ext := range parser.GetSupportedExtensions() {
		m.parsers[ext] = parser
	}
}

// ParseDirectory parses all supported files in a directory
func (m *Manager) ParseDirectory(path string) ([]model.Function, []model.File, []model.Package, error) {
	var allFunctions []model.Function
	var allFiles []model.File
	packages := make(map[string]*model.Package)

	err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Check if we should skip this file
		if m.shouldSkipFile(filePath) {
			return nil
		}

		// Find appropriate parser for this file
		parser := m.getParserForFile(filePath)
		if parser == nil {
			return nil // Skip unsupported files
		}

		relPath, err := filepath.Rel(path, filePath)
		if err != nil {
			return err
		}

		functions, fileInfo, err := parser.ParseFile(filePath, relPath)
		if err != nil {
			return err
		}

		allFunctions = append(allFunctions, functions...)
		allFiles = append(allFiles, *fileInfo)

		// Update package info
		pkgName := fileInfo.Package
		if pkg, exists := packages[pkgName]; exists {
			pkg.Files = append(pkg.Files, relPath)
			for _, fn := range functions {
				pkg.Functions = append(pkg.Functions, fn.Name)
			}
		} else {
			packages[pkgName] = &model.Package{
				Name:      pkgName,
				Path:      filepath.Dir(relPath),
				Files:     []string{relPath},
				Functions: make([]string, 0),
			}
			for _, fn := range functions {
				packages[pkgName].Functions = append(packages[pkgName].Functions, fn.Name)
			}
		}

		return nil
	})

	if err != nil {
		return nil, nil, nil, err
	}

	// Convert packages map to slice
	var packageSlice []model.Package
	for _, pkg := range packages {
		packageSlice = append(packageSlice, *pkg)
	}

	return allFunctions, allFiles, packageSlice, nil
}

// shouldSkipFile determines if a file should be skipped
func (m *Manager) shouldSkipFile(filePath string) bool {
	// Skip test files unless explicitly included
	if !m.includeTests && isTestFile(filePath) {
		return true
	}

	// Skip common directories
	dir := filepath.Base(filepath.Dir(filePath))
	if dir == ".git" || dir == "vendor" || dir == "node_modules" {
		return true
	}

	return false
}

// getParserForFile finds the appropriate parser for a given file
func (m *Manager) getParserForFile(filePath string) Parser {
	ext := strings.ToLower(filepath.Ext(filePath))
	return m.parsers[ext]
}

// GetSupportedLanguages returns a list of supported languages
func (m *Manager) GetSupportedLanguages() []string {
	languages := make(map[string]bool)
	for _, parser := range m.parsers {
		languages[parser.GetLanguageName()] = true
	}

	var result []string
	for lang := range languages {
		result = append(result, lang)
	}
	return result
}
