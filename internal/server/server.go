package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"code-grain/internal/model"
)

type Server struct {
	port     string
	codebase *model.Codebase
}

func NewServer(port string) *Server {
	return &Server{
		port: port,
	}
}

func (s *Server) LoadCodebase(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read codebase file: %w", err)
	}

	var codebase model.Codebase
	err = json.Unmarshal(data, &codebase)
	if err != nil {
		return fmt.Errorf("failed to parse codebase JSON: %w", err)
	}

	s.codebase = &codebase
	return nil
}

func (s *Server) Start() error {
	// Serve static files
	http.HandleFunc("/", s.handleIndex)
	http.HandleFunc("/api/codebase", s.handleCodebaseAPI)
	http.HandleFunc("/api/complexity", s.handleComplexityAPI)
	http.HandleFunc("/api/hotspots", s.handleHotspotsAPI)
	http.HandleFunc("/api/packages", s.handlePackagesAPI)

	fmt.Printf("Starting Code Grain visualization server on http://localhost:%s\n", s.port)
	return http.ListenAndServe(":"+s.port, nil)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Get current working directory and construct absolute path
	wd, err := os.Getwd()
	if err != nil {
		http.Error(w, "Failed to get working directory", http.StatusInternalServerError)
		return
	}

	htmlPath := filepath.Join(wd, "web", "index.html")

	// Check if file exists
	if _, err := os.Stat(htmlPath); os.IsNotExist(err) {
		http.Error(w, fmt.Sprintf("HTML file not found: %s", htmlPath), http.StatusNotFound)
		return
	}

	// Serve the HTML file
	http.ServeFile(w, r, htmlPath)
}

func (s *Server) handleCodebaseAPI(w http.ResponseWriter, r *http.Request) {
	if s.codebase == nil {
		http.Error(w, "No codebase loaded", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.codebase)
}

func (s *Server) handleComplexityAPI(w http.ResponseWriter, r *http.Request) {
	if s.codebase == nil {
		http.Error(w, "No codebase loaded", http.StatusNotFound)
		return
	}

	// Return complexity statistics
	response := map[string]interface{}{
		"average_complexity": s.codebase.Metadata.Complexity.AverageComplexity,
		"max_complexity":     s.codebase.Metadata.Complexity.MaxComplexity,
		"complex_functions":  s.codebase.Metadata.Complexity.ComplexFunctions,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleHotspotsAPI(w http.ResponseWriter, r *http.Request) {
	if s.codebase == nil {
		http.Error(w, "No codebase loaded", http.StatusNotFound)
		return
	}

	// Return top 10 most complex functions
	var hotspots []map[string]interface{}
	for _, fn := range s.codebase.Functions {
		if fn.Complexity > 5 {
			hotspots = append(hotspots, map[string]interface{}{
				"name":       fn.Name,
				"file":       fn.File,
				"package":    fn.Package,
				"complexity": fn.Complexity,
				"length":     fn.Length,
				"depth":      fn.Depth,
			})
		}
	}

	// Sort by complexity and take top 10
	if len(hotspots) > 10 {
		hotspots = hotspots[:10]
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(hotspots)
}

func (s *Server) handlePackagesAPI(w http.ResponseWriter, r *http.Request) {
	if s.codebase == nil {
		http.Error(w, "No codebase loaded", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.codebase.Packages)
}
