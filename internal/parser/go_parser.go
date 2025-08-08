package parser

import (
	"go/ast"
	"go/parser"

	"code-grain/internal/model"
)

// GoParser implements the Parser interface for Go files
type GoParser struct {
	*BaseParser
}

func NewGoParser(includeTests bool) *GoParser {
	return &GoParser{
		BaseParser: NewBaseParser(includeTests),
	}
}

func (gp *GoParser) ParseFile(filePath, relPath string) ([]model.Function, *model.File, error) {
	file, err := parser.ParseFile(gp.fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, nil, err
	}

	var functions []model.Function
	var functionNames []string

	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Name != nil {
				fn := gp.analyzeFunction(x, filePath, relPath, file.Name.Name)
				functions = append(functions, fn)
				functionNames = append(functionNames, fn.Name)
			}
		}
		return true
	})

	fileInfo := &model.File{
		Path:       relPath,
		Package:    file.Name.Name,
		Functions:  functionNames,
		Lines:      gp.fset.File(file.Pos()).LineCount(),
		Complexity: gp.calculateFileComplexity(functions),
	}

	return functions, fileInfo, nil
}

func (gp *GoParser) GetSupportedExtensions() []string {
	return []string{".go"}
}

func (gp *GoParser) GetLanguageName() string {
	return "Go"
}

func (gp *GoParser) analyzeFunction(fn *ast.FuncDecl, filePath, relPath, packageName string) model.Function {
	startPos := gp.fset.Position(fn.Pos())
	endPos := gp.fset.Position(fn.End())

	complexity := gp.calculateComplexity(fn)
	length := endPos.Line - startPos.Line + 1
	depth := gp.calculateDepth(fn)

	return model.Function{
		Name:       fn.Name.Name,
		File:       relPath,
		Package:    packageName,
		LineStart:  startPos.Line,
		LineEnd:    endPos.Line,
		Complexity: complexity,
		Length:     length,
		Depth:      depth,
	}
}

func (gp *GoParser) calculateComplexity(fn *ast.FuncDecl) int {
	complexity := 1 // Base complexity

	ast.Inspect(fn, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt,
			*ast.SelectStmt, *ast.CaseClause, *ast.TypeSwitchStmt:
			complexity++
		}
		return true
	})

	return complexity
}

func (gp *GoParser) calculateDepth(fn *ast.FuncDecl) int {
	maxDepth := 0
	currentDepth := 0

	ast.Inspect(fn, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.BlockStmt:
			currentDepth++
			if currentDepth > maxDepth {
				maxDepth = currentDepth
			}
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt,
			*ast.SelectStmt, *ast.CaseClause, *ast.TypeSwitchStmt:
			currentDepth++
			if currentDepth > maxDepth {
				maxDepth = currentDepth
			}
		}
		return true
	})

	return maxDepth
}

func (gp *GoParser) calculateFileComplexity(functions []model.Function) int {
	total := 0
	for _, fn := range functions {
		total += fn.Complexity
	}
	return total
}
