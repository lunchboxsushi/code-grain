# Multi-Language Architecture

Code Grain now supports multiple programming languages through a flexible, extensible architecture.

## Architecture Overview

### Core Components

1. **Parser Interface** (`internal/parser/interface.go`)
   - Defines the `Parser` interface that all language parsers must implement
   - Provides common functionality through `BaseParser`
   - Handles test file detection and directory skipping

2. **Parser Manager** (`internal/parser/manager.go`)
   - Coordinates multiple language parsers
   - Automatically selects the appropriate parser based on file extension
   - Provides unified parsing interface

3. **Language-Specific Parsers**
   - **Go Parser** (`internal/parser/go_parser.go`) - Uses Go's AST
   - **JavaScript Parser** (`internal/parser/javascript_parser.go`) - Regex-based parsing
   - **TypeScript Parser** (`internal/parser/typescript_parser.go`) - Extends JavaScript parser

## Supported Languages

### ✅ **Go** (`.go`)
- **Parser**: AST-based using `go/ast`
- **Features**: 
  - Function declarations and methods
  - Cyclomatic complexity calculation
  - Nesting depth analysis
  - Package structure detection

### ✅ **JavaScript** (`.js`, `.mjs`)
- **Parser**: Regex-based pattern matching
- **Features**:
  - Function declarations (`function`, arrow functions, const/let assignments)
  - Export statements
  - Basic complexity calculation
  - Function boundary detection

### ✅ **TypeScript** (`.ts`, `.tsx`)
- **Parser**: Extends JavaScript parser
- **Features**:
  - All JavaScript features
  - Type annotations
  - Class methods
  - Interface implementations

## Extending to New Languages

Adding support for a new language is straightforward:

1. **Create a new parser** implementing the `Parser` interface:
   ```go
   type MyLanguageParser struct {
       *BaseParser
   }
   
   func (mlp *MyLanguageParser) ParseFile(filePath, relPath string) ([]model.Function, *model.File, error) {
       // Implementation
   }
   
   func (mlp *MyLanguageParser) GetSupportedExtensions() []string {
       return []string{".mylang"}
   }
   
   func (mlp *MyLanguageParser) GetLanguageName() string {
       return "MyLanguage"
   }
   ```

2. **Register the parser** in the manager:
   ```go
   manager.RegisterParser(NewMyLanguageParser(includeTests))
   ```

## Benefits

### 🔄 **Language Agnostic**
- Same analysis capabilities across all supported languages
- Unified data model regardless of source language
- Consistent complexity and metrics calculation

### 🚀 **Extensible**
- Easy to add new language support
- Pluggable parser architecture
- No changes needed to core analysis logic

### 📊 **Unified Insights**
- Cross-language complexity comparison
- Language-agnostic ownership analysis
- Consistent hotspot detection

## Current Status

- **Go**: Fully implemented with AST parsing
- **JavaScript**: Basic implementation with regex parsing
- **TypeScript**: Basic implementation extending JavaScript parser

## Future Enhancements

1. **Improved JavaScript/TypeScript Parsing**
   - Use proper AST parsers (esprima, acorn)
   - Better function boundary detection
   - More accurate complexity calculation

2. **Additional Languages**
   - Python (`.py`)
   - Java (`.java`)
   - C# (`.cs`)
   - Rust (`.rs`)

3. **Language-Specific Features**
   - Go: Interface analysis, goroutine detection
   - JavaScript: Module analysis, async/await patterns
   - TypeScript: Type complexity, interface implementations

## Usage

The tool automatically detects and parses files based on their extensions:

```bash
# Analyze a mixed-language project
./code-grain analyze /path/to/project

# Results show supported languages
Supported languages: Go, JavaScript, TypeScript
```

The architecture ensures that **Code Grain is not painted into a Go-only corner** and can easily expand to support any programming language while maintaining consistent analysis capabilities. 