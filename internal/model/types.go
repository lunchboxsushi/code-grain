package model

import (
	"time"
)

// Codebase represents the entire analyzed codebase
type Codebase struct {
	Path      string     `json:"path"`
	Functions []Function `json:"functions"`
	Files     []File     `json:"files"`
	Packages  []Package  `json:"packages"`
	Metadata  Metadata   `json:"metadata"`
}

// Function represents a function in the codebase
type Function struct {
	Name       string    `json:"name"`
	File       string    `json:"file"`
	Package    string    `json:"package"`
	LineStart  int       `json:"line_start"`
	LineEnd    int       `json:"line_end"`
	Complexity int       `json:"complexity"`
	Length     int       `json:"length"`
	Depth      int       `json:"depth"`
	Ownership  Ownership `json:"ownership"`
	History    History   `json:"history"`
}

// File represents a source file
type File struct {
	Path       string    `json:"path"`
	Package    string    `json:"package"`
	Functions  []string  `json:"functions"`
	Lines      int       `json:"lines"`
	Complexity int       `json:"complexity"`
	Ownership  Ownership `json:"ownership"`
	History    History   `json:"history"`
}

// Package represents a Go package
type Package struct {
	Name      string   `json:"name"`
	Path      string   `json:"path"`
	Files     []string `json:"files"`
	Functions []string `json:"functions"`
}

// Ownership represents who owns a piece of code
type Ownership struct {
	PrimaryAuthor string            `json:"primary_author"`
	Authors       map[string]int    `json:"authors"`
	LastModified  time.Time         `json:"last_modified"`
	CommitCount   int               `json:"commit_count"`
	AuthorStats   map[string]Author `json:"author_stats"`
}

// Author represents an author's contribution
type Author struct {
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	CommitCount  int       `json:"commit_count"`
	FirstCommit  time.Time `json:"first_commit"`
	LastCommit   time.Time `json:"last_commit"`
	LinesAdded   int       `json:"lines_added"`
	LinesRemoved int       `json:"lines_removed"`
}

// History represents the change history of a code element
type History struct {
	Commits     []Commit  `json:"commits"`
	ChangeCount int       `json:"change_count"`
	LastChanged time.Time `json:"last_changed"`
	Stability   float64   `json:"stability"`
	ChurnRate   float64   `json:"churn_rate"`
}

// Commit represents a git commit
type Commit struct {
	Hash         string    `json:"hash"`
	Author       string    `json:"author"`
	Email        string    `json:"email"`
	Message      string    `json:"message"`
	Timestamp    time.Time `json:"timestamp"`
	LinesAdded   int       `json:"lines_added"`
	LinesRemoved int       `json:"lines_removed"`
}

// Metadata contains analysis metadata
type Metadata struct {
	AnalyzedAt     time.Time       `json:"analyzed_at"`
	TotalFiles     int             `json:"total_files"`
	TotalFunctions int             `json:"total_functions"`
	TotalLines     int             `json:"total_lines"`
	GitHistory     bool            `json:"git_history"`
	Complexity     ComplexityStats `json:"complexity"`
}

// ComplexityStats contains complexity metrics
type ComplexityStats struct {
	AverageFunctionLength float64 `json:"average_function_length"`
	AverageComplexity     float64 `json:"average_complexity"`
	MaxComplexity         int     `json:"max_complexity"`
	ComplexFunctions      int     `json:"complex_functions"`
}
