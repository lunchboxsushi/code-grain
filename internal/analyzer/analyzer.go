package analyzer

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"code-grain/internal/git"
	"code-grain/internal/model"
	"code-grain/internal/parser"
)

type Analyzer struct {
	ParserManager *parser.Manager
	git           *git.History
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		ParserManager: parser.NewManager(false),
		git:           git.NewHistory(),
	}
}

func NewAnalyzerWithTests() *Analyzer {
	return &Analyzer{
		ParserManager: parser.NewManager(true),
		git:           git.NewHistory(),
	}
}

func (a *Analyzer) Analyze(path string, includeGit bool) (*model.Codebase, error) {
	fmt.Printf("Starting analysis of: %s\n", path)

	codebase := &model.Codebase{
		Path:     path,
		Metadata: model.Metadata{},
	}

	// Parse source code structure
	functions, files, packages, err := a.ParserManager.ParseDirectory(path)
	if err != nil {
		return nil, fmt.Errorf("failed to parse directory: %w", err)
	}

	codebase.Functions = functions
	codebase.Files = files
	codebase.Packages = packages

	// Update metadata
	codebase.Metadata.AnalyzedAt = time.Now()
	codebase.Metadata.TotalFiles = len(files)
	codebase.Metadata.TotalFunctions = len(functions)
	codebase.Metadata.TotalLines = a.calculateTotalLines(files)

	// Calculate complexity stats
	codebase.Metadata.Complexity = a.calculateComplexityStats(functions)

	// Analyze git history if requested
	if includeGit {
		fmt.Println("Analyzing git history...")
		codebase.Metadata.GitHistory = true

		err = a.git.AnalyzeHistory(path, codebase)
		if err != nil {
			fmt.Printf("Warning: Git history analysis failed: %v\n", err)
		}
	}

	return codebase, nil
}

func (a *Analyzer) SaveResults(codebase *model.Codebase, outputPath string) error {
	data, err := json.MarshalIndent(codebase, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal results: %w", err)
	}

	err = os.WriteFile(outputPath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write results: %w", err)
	}

	return nil
}

func (a *Analyzer) calculateTotalLines(files []model.File) int {
	total := 0
	for _, file := range files {
		total += file.Lines
	}
	return total
}

func (a *Analyzer) calculateComplexityStats(functions []model.Function) model.ComplexityStats {
	if len(functions) == 0 {
		return model.ComplexityStats{}
	}

	var totalLength, totalComplexity, maxComplexity, complexCount int

	for _, fn := range functions {
		totalLength += fn.Length
		totalComplexity += fn.Complexity

		if fn.Complexity > maxComplexity {
			maxComplexity = fn.Complexity
		}

		if fn.Complexity > 10 {
			complexCount++
		}
	}

	return model.ComplexityStats{
		AverageFunctionLength: float64(totalLength) / float64(len(functions)),
		AverageComplexity:     float64(totalComplexity) / float64(len(functions)),
		MaxComplexity:         maxComplexity,
		ComplexFunctions:      complexCount,
	}
}
