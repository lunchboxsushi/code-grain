# Code Grain

A tool for understanding the structure, evolution, and social dynamics of codebases.

## Problem

Modern codebases are large, evolving, and touched by many hands, but developers lack a unified way to understand their codebase holistically. Static analysis tools only flag style issues, linters focus on formatting, Git provides raw history, and ticket systems are disconnected from the code itself.

## What Code Grain Solves

Code Grain builds a **cached, structured model** of your codebase that:

- Parses AST + structure
- Integrates Git history  
- Optionally links tickets

Then it lets you **query and explore** that model to answer real-world investigative questions.

## Key Features

- **Visual hotspots** - Identify complex or frequently changed areas
- **Ownership maps** - See who owns what parts of the codebase
- **Change patterns** - Understand which code churns the most
- **Structural complexity** - Find functions that are too long, deep, or tangled
- **Historical fragility** - Discover code that was stable until it wasn't

## What Code Grain Is Not

- Not a linter
- Not a CI gate  
- Not a replacement for existing tools

Code Grain is a **lens** — for when you need to understand the truth of your codebase.

## Installation

```bash
go install github.com/yourusername/code-grain@latest
```

## Usage

```bash
# Analyze current directory
code-grain analyze

# Show change hotspots
code-grain hotspots
```

## Development

```bash
# Build the project
go build

# Run tests
go test ./...

# Run with debug logging
DEBUG=true go run main.go
```

## License

MIT 