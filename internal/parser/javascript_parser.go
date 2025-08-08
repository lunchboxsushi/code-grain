package parser

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"code-grain/internal/model"
)

// JavaScriptParser implements the Parser interface for JavaScript files
type JavaScriptParser struct {
	*BaseParser
}

func NewJavaScriptParser(includeTests bool) *JavaScriptParser {
	return &JavaScriptParser{
		BaseParser: NewBaseParser(includeTests),
	}
}

func (jsp *JavaScriptParser) ParseFile(filePath, relPath string) ([]model.Function, *model.File, error) {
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

		// Look for function declarations
		if fn := jsp.parseFunctionDeclaration(line, lineNum, relPath, filePath); fn != nil {
			functions = append(functions, *fn)
			functionNames = append(functionNames, fn.Name)
		}
	}

	// Calculate function boundaries and complexity
	jsp.calculateFunctionBoundaries(functions, lines)
	jsp.calculateComplexity(functions, lines)

	fileInfo := &model.File{
		Path:       relPath,
		Package:    jsp.extractPackageName(filePath),
		Functions:  functionNames,
		Lines:      len(lines),
		Complexity: jsp.calculateFileComplexity(functions),
	}

	return functions, fileInfo, nil
}

func (jsp *JavaScriptParser) GetSupportedExtensions() []string {
	return []string{".js", ".mjs"}
}

func (jsp *JavaScriptParser) GetLanguageName() string {
	return "JavaScript"
}

func (jsp *JavaScriptParser) parseFunctionDeclaration(line string, lineNum int, relPath, filePath string) *model.Function {
	// Match various JavaScript function patterns
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`^\s*(?:export\s+)?(?:async\s+)?function\s+(\w+)\s*\(`),
		regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)\s*=\s*(?:async\s+)?function\s*\(`),
		regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)\s*=\s*(?:async\s+)?\([^)]*\)\s*=>`),
		regexp.MustCompile(`^\s*(?:export\s+)?(\w+)\s*:\s*(?:async\s+)?function\s*\(`),
		regexp.MustCompile(`^\s*(?:export\s+)?(\w+)\s*\([^)]*\)\s*{`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindStringSubmatch(line)
		if len(matches) > 1 {
			return &model.Function{
				Name:       matches[1],
				File:       relPath,
				Package:    jsp.extractPackageName(filePath),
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

func (jsp *JavaScriptParser) calculateFunctionBoundaries(functions []model.Function, lines []string) {
	for i := range functions {
		startLine := functions[i].LineStart
		depth := 0
		endLine := startLine

		for lineNum := startLine - 1; lineNum < len(lines); lineNum++ {
			line := lines[lineNum]

			// Count opening braces
			depth += strings.Count(line, "{")
			// Count closing braces
			depth -= strings.Count(line, "}")

			if depth <= 0 && lineNum > startLine-1 {
				endLine = lineNum + 1
				break
			}
		}

		functions[i].LineEnd = endLine
		functions[i].Length = endLine - startLine + 1
	}
}

func (jsp *JavaScriptParser) calculateComplexity(functions []model.Function, lines []string) {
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

			// Count complexity factors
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
		}

		functions[i].Complexity = complexity
		functions[i].Depth = maxDepth
	}
}

func (jsp *JavaScriptParser) calculateFileComplexity(functions []model.Function) int {
	total := 0
	for _, fn := range functions {
		total += fn.Complexity
	}
	return total
}

func (jsp *JavaScriptParser) extractPackageName(filePath string) string {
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
