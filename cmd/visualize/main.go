package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"code-grain/internal/model"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: visualize <codebase.json>")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Printf("Failed to read file: %v\n", err)
		os.Exit(1)
	}

	var codebase model.Codebase
	err = json.Unmarshal(data, &codebase)
	if err != nil {
		fmt.Printf("Failed to parse JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Code Grain Analysis Results\n")
	fmt.Printf("==========================\n\n")

	fmt.Printf("Codebase: %s\n", codebase.Path)
	fmt.Printf("Analyzed: %s\n", codebase.Metadata.AnalyzedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Files: %d\n", codebase.Metadata.TotalFiles)
	fmt.Printf("Functions: %d\n", codebase.Metadata.TotalFunctions)
	fmt.Printf("Total Lines: %d\n\n", codebase.Metadata.TotalLines)

	fmt.Printf("Complexity Statistics:\n")
	fmt.Printf("  Average Function Length: %.1f lines\n", codebase.Metadata.Complexity.AverageFunctionLength)
	fmt.Printf("  Average Complexity: %.1f\n", codebase.Metadata.Complexity.AverageComplexity)
	fmt.Printf("  Max Complexity: %d\n", codebase.Metadata.Complexity.MaxComplexity)
	fmt.Printf("  Complex Functions (>10): %d\n\n", codebase.Metadata.Complexity.ComplexFunctions)

	// Show most complex functions
	fmt.Printf("Most Complex Functions:\n")
	sort.Slice(codebase.Functions, func(i, j int) bool {
		return codebase.Functions[i].Complexity > codebase.Functions[j].Complexity
	})

	for i, fn := range codebase.Functions[:5] {
		fmt.Printf("  %d. %s (%s) - Complexity: %d, Lines: %d\n",
			i+1, fn.Name, fn.File, fn.Complexity, fn.Length)
	}

	fmt.Printf("\nLargest Functions:\n")
	sort.Slice(codebase.Functions, func(i, j int) bool {
		return codebase.Functions[i].Length > codebase.Functions[j].Length
	})

	for i, fn := range codebase.Functions[:5] {
		fmt.Printf("  %d. %s (%s) - Lines: %d, Complexity: %d\n",
			i+1, fn.Name, fn.File, fn.Length, fn.Complexity)
	}

	fmt.Printf("\nPackages:\n")
	for _, pkg := range codebase.Packages {
		fmt.Printf("  %s (%s) - %d files, %d functions\n",
			pkg.Name, pkg.Path, len(pkg.Files), len(pkg.Functions))
	}
}
