package parser

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"code-grain/internal/model"
)

// TypeScriptParser implements the Parser interface for TypeScript files
type TypeScriptParser struct {
	*JavaScriptParser
}

func NewTypeScriptParser(includeTests bool) *TypeScriptParser {
	return &TypeScriptParser{
		JavaScriptParser: NewJavaScriptParser(includeTests),
	}
}

func (tsp *TypeScriptParser) GetSupportedExtensions() []string {
	return []string{".ts", ".tsx"}
}

func (tsp *TypeScriptParser) GetLanguageName() string {
	return "TypeScript"
}

func (tsp *TypeScriptParser) ParseFile(filePath, relPath string) ([]model.Function, *model.File, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	var functions []model.Function
	var functionNames []string
	var lines []string

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		lines = append(lines, line)

		// Look for function declarations (including TypeScript-specific patterns)
		if fn := tsp.parseFunctionDeclaration(line, lineNum, relPath, filePath); fn != nil {
			functions = append(functions, *fn)
			functionNames = append(functionNames, fn.Name)
		}
	}

	// Calculate function boundaries and complexity
	tsp.calculateFunctionBoundaries(functions, lines)
	tsp.calculateComplexity(functions, lines)

	fileInfo := &model.File{
		Path:       relPath,
		Package:    tsp.extractPackageName(filePath),
		Functions:  functionNames,
		Lines:      len(lines),
		Complexity: tsp.calculateFileComplexity(functions),
	}

	return functions, fileInfo, nil
}

func (tsp *TypeScriptParser) parseFunctionDeclaration(line string, lineNum int, relPath, filePath string) *model.Function {
	// Match TypeScript function patterns (including type annotations)
	patterns := []*regexp.Regexp{
		// Standard function declarations
		regexp.MustCompile(`^\s*(?:export\s+)?(?:async\s+)?function\s+(\w+)\s*\(`),
		regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)\s*:\s*(?:async\s+)?\([^)]*\)\s*=>`),
		regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)\s*=\s*(?:async\s+)?\([^)]*\)\s*=>`),
		regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)\s*=\s*(?:async\s+)?function\s*\(`),

		// TypeScript-specific patterns
		regexp.MustCompile(`^\s*(?:export\s+)?(\w+)\s*:\s*(?:async\s+)?function\s*\([^)]*\)\s*:\s*\w+`),
		regexp.MustCompile(`^\s*(?:export\s+)?(\w+)\s*\([^)]*\)\s*:\s*\w+\s*{`),
		regexp.MustCompile(`^\s*(?:export\s+)?(\w+)\s*\([^)]*\)\s*{`),

		// Class methods
		regexp.MustCompile(`^\s*(?:public|private|protected)?\s*(?:static\s+)?(\w+)\s*\([^)]*\)\s*:\s*\w+`),
		regexp.MustCompile(`^\s*(?:public|private|protected)?\s*(?:static\s+)?(\w+)\s*\([^)]*\)\s*{`),

		// Arrow functions with types
		regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)\s*:\s*(?:async\s+)?\([^)]*\)\s*=>\s*{`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindStringSubmatch(line)
		if len(matches) > 1 {
			return &model.Function{
				Name:       matches[1],
				File:       relPath,
				Package:    tsp.extractPackageName(filePath),
				LineStart:  lineNum,
				LineEnd:    lineNum, // Will be updated later
				Complexity: 1,       // Will be calculated later
				Length:     1,       // Will be calculated later
				Depth:      1,       // Will be calculated later
			}
		}
	}

	return nil
}

func (tsp *TypeScriptParser) calculateComplexity(functions []model.Function, lines []string) {
	for i := range functions {
		complexity := 1 // Base complexity
		depth := 0
		maxDepth := 0

		for lineNum := functions[i].LineStart - 1; lineNum < functions[i].LineEnd; lineNum++ {
			if lineNum >= len(lines) {
				break
			}
			line := lines[lineNum]

			// Count nesting depth
			depth += strings.Count(line, "{")
			if depth > maxDepth {
				maxDepth = depth
			}
			depth -= strings.Count(line, "}")

			// Count complexity factors (including TypeScript-specific ones)
			if strings.Contains(line, "if ") || strings.Contains(line, "if(") {
				complexity++
			}
			if strings.Contains(line, "for ") || strings.Contains(line, "for(") {
				complexity++
			}
			if strings.Contains(line, "while ") || strings.Contains(line, "while(") {
				complexity++
			}
			if strings.Contains(line, "switch ") || strings.Contains(line, "switch(") {
				complexity++
			}
			if strings.Contains(line, "case ") {
				complexity++
			}
			if strings.Contains(line, "catch ") || strings.Contains(line, "catch(") {
				complexity++
			}
			// TypeScript-specific complexity factors
			if strings.Contains(line, "try ") {
				complexity++
			}
			if strings.Contains(line, "throw ") {
				complexity++
			}
		}

		functions[i].Complexity = complexity
		functions[i].Depth = maxDepth
	}
}

func (tsp *TypeScriptParser) extractPackageName(filePath string) string {
	// Try to extract package name from package.json or use directory name
	dir := filepath.Dir(filePath)
	packagePath := filepath.Join(dir, "package.json")

	if _, err := os.Stat(packagePath); err == nil {
		// In a real implementation, we'd parse package.json
		// For now, use directory name
		return filepath.Base(dir)
	}

	return filepath.Base(dir)
}
