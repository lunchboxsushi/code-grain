package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"code-grain/internal/analyzer"
	"code-grain/internal/query"
	"code-grain/internal/server"
)

func HandleAnalyze(args []string) {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	output := fs.String("output", "codebase.json", "Output file for analysis results")
	includeGit := fs.Bool("git", true, "Include git history analysis")
	includeTests := fs.Bool("tests", false, "Include test files in analysis")
	fs.Parse(args)

	path := "."
	remainingArgs := fs.Args()
	if len(remainingArgs) > 0 {
		path = remainingArgs[0]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		fmt.Printf("Error resolving path: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Analyzing codebase at: %s\n", absPath)
	fmt.Printf("Output file: %s\n", *output)

	var analyzerInstance *analyzer.Analyzer
	if *includeTests {
		analyzerInstance = analyzer.NewAnalyzerWithTests()
		fmt.Println("Including test files in analysis")
	} else {
		analyzerInstance = analyzer.NewAnalyzer()
		fmt.Println("Excluding test files from analysis")
	}

	codebase, err := analyzerInstance.Analyze(absPath, *includeGit)
	if err != nil {
		fmt.Printf("Analysis failed: %v\n", err)
		os.Exit(1)
	}

	err = analyzerInstance.SaveResults(codebase, *output)
	if err != nil {
		fmt.Printf("Failed to save results: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Analysis complete. Results saved to: %s\n", *output)
	fmt.Printf("Files analyzed: %d\n", codebase.Metadata.TotalFiles)
	fmt.Printf("Functions found: %d\n", codebase.Metadata.TotalFunctions)
	fmt.Printf("Total lines: %d\n", codebase.Metadata.TotalLines)
	fmt.Printf("Supported languages: %s\n", strings.Join(analyzerInstance.ParserManager.GetSupportedLanguages(), ", "))
}

func HandleQuery(args []string) {
	fs := flag.NewFlagSet("query", flag.ExitOnError)
	input := fs.String("input", "codebase.json", "Input file with analysis results")
	format := fs.String("format", "text", "Output format (text, json)")
	fs.Parse(args)

	if len(fs.Args()) == 0 {
		fmt.Println("Query command requires a query string")
		fmt.Println("Example: code-grain query 'functions longer than 50 lines'")
		os.Exit(1)
	}

	queryStr := fs.Args()[0]

	engine := query.NewEngine()
	err := engine.LoadFromFile(*input)
	if err != nil {
		fmt.Printf("Failed to load analysis data: %v\n", err)
		os.Exit(1)
	}

	results, err := engine.Query(queryStr)
	if err != nil {
		fmt.Printf("Query failed: %v\n", err)
		os.Exit(1)
	}

	if *format == "json" {
		fmt.Println(results.JSON())
	} else {
		fmt.Println(results.Text())
	}
}

func HandleOwnership(args []string) {
	fs := flag.NewFlagSet("ownership", flag.ExitOnError)
	input := fs.String("input", "codebase.json", "Input file with analysis results")
	format := fs.String("format", "text", "Output format (text, json)")
	fs.Parse(args)

	engine := query.NewEngine()
	err := engine.LoadFromFile(*input)
	if err != nil {
		fmt.Printf("Failed to load analysis data: %v\n", err)
		os.Exit(1)
	}

	results, err := engine.GenerateOwnershipReport()
	if err != nil {
		fmt.Printf("Ownership report generation failed: %v\n", err)
		os.Exit(1)
	}

	if *format == "json" {
		fmt.Println(results.JSON())
	} else {
		fmt.Println(results.Text())
	}
}

func HandleHotspots(args []string) {
	fs := flag.NewFlagSet("hotspots", flag.ExitOnError)
	input := fs.String("input", "codebase.json", "Input file with analysis results")
	format := fs.String("format", "text", "Output format (text, json)")
	threshold := fs.Int("threshold", 10, "Minimum change count to consider a hotspot")
	fs.Parse(args)

	engine := query.NewEngine()
	err := engine.LoadFromFile(*input)
	if err != nil {
		fmt.Printf("Failed to load analysis data: %v\n", err)
		os.Exit(1)
	}

	results, err := engine.FindHotspots(*threshold)
	if err != nil {
		fmt.Printf("Hotspot analysis failed: %v\n", err)
		os.Exit(1)
	}

	if *format == "json" {
		fmt.Println(results.JSON())
	} else {
		fmt.Println(results.Text())
	}
}

func HandleServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	port := fs.String("port", "8080", "Port to run the server on")
	input := fs.String("input", "codebase.json", "Input file with analysis results")
	fs.Parse(args)

	// Create and configure server
	srv := server.NewServer(*port)

	// Load codebase data
	err := srv.LoadCodebase(*input)
	if err != nil {
		fmt.Printf("Failed to load codebase data: %v\n", err)
		fmt.Printf("Make sure you have run 'code-grain analyze' first\n")
		os.Exit(1)
	}

	fmt.Printf("Starting Code Grain visualization server...\n")
	fmt.Printf("Open your browser to: http://localhost:%s\n", *port)
	fmt.Printf("Press Ctrl+C to stop the server\n")

	// Start the server
	err = srv.Start()
	if err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
		os.Exit(1)
	}
}
