package main

import (
	"fmt"
	"os"

	"code-grain/internal/cli"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Code Grain - Understand your codebase")
		fmt.Println("Usage: code-grain <command> [options]")
		fmt.Println("Commands:")
		fmt.Println("  analyze    - Analyze current directory")
		fmt.Println("  query      - Query the codebase model")
		fmt.Println("  ownership  - Generate ownership report")
		fmt.Println("  hotspots   - Show change hotspots")
		fmt.Println("  help       - Show this help")
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "analyze":
		cli.HandleAnalyze(args)
	case "query":
		cli.HandleQuery(args)
	case "ownership":
		cli.HandleOwnership(args)
	case "hotspots":
		cli.HandleHotspots(args)
	case "serve":
		cli.HandleServe(args)
	case "help":
		fmt.Println("Code Grain - Understand your codebase")
		fmt.Println("Usage: code-grain <command> [options]")
		fmt.Println("Commands:")
		fmt.Println("  analyze    - Analyze current directory")
		fmt.Println("  query      - Query the codebase model")
		fmt.Println("  ownership  - Generate ownership report")
		fmt.Println("  hotspots   - Show change hotspots")
		fmt.Println("  help       - Show this help")
	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Use 'code-grain help' for usage information")
		os.Exit(1)
	}
}
