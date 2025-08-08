package git

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"code-grain/internal/model"
)

type History struct{}

func NewHistory() *History {
	return &History{}
}

func (h *History) AnalyzeHistory(path string, codebase *model.Codebase) error {
	// Analyze git history for each file
	for i := range codebase.Files {
		filePath := filepath.Join(path, codebase.Files[i].Path)
		history, err := h.getFileHistory(filePath)
		if err != nil {
			continue
		}
		codebase.Files[i].History = history
		codebase.Files[i].Ownership = h.calculateOwnership(history)
	}

	// Analyze git history for each function
	for i := range codebase.Functions {
		filePath := filepath.Join(path, codebase.Functions[i].File)
		history, err := h.getFunctionHistory(filePath, codebase.Functions[i])
		if err != nil {
			continue
		}
		codebase.Functions[i].History = history
		codebase.Functions[i].Ownership = h.calculateOwnership(history)
	}

	return nil
}

func (h *History) getFileHistory(filePath string) (model.History, error) {
	cmd := exec.Command("git", "log", "--follow", "--format=%H|%an|%ae|%at|%s", "--numstat", filePath)
	cmd.Dir = filepath.Dir(filePath)

	output, err := cmd.Output()
	if err != nil {
		return model.History{}, err
	}

	return h.parseGitLog(string(output))
}

func (h *History) getFunctionHistory(filePath string, function model.Function) (model.History, error) {
	// Get git blame for the specific function lines
	cmd := exec.Command("git", "blame", "-L",
		strconv.Itoa(function.LineStart)+","+strconv.Itoa(function.LineEnd),
		filePath)
	cmd.Dir = filepath.Dir(filePath)

	output, err := cmd.Output()
	if err != nil {
		return model.History{}, err
	}

	return h.parseGitBlame(string(output))
}

func (h *History) parseGitLog(logOutput string) (model.History, error) {
	var commits []model.Commit
	lines := strings.Split(logOutput, "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.Split(line, "|")
		if len(parts) < 5 {
			continue
		}

		timestamp, err := strconv.ParseInt(parts[3], 10, 64)
		if err != nil {
			continue
		}

		commit := model.Commit{
			Hash:      parts[0],
			Author:    parts[1],
			Email:     parts[2],
			Timestamp: time.Unix(timestamp, 0),
			Message:   parts[4],
		}

		commits = append(commits, commit)
	}

	return model.History{
		Commits:     commits,
		ChangeCount: len(commits),
		LastChanged: h.getLastChanged(commits),
		Stability:   h.calculateStability(commits),
		ChurnRate:   h.calculateChurnRate(commits),
	}, nil
}

func (h *History) parseGitBlame(blameOutput string) (model.History, error) {
	var commits []model.Commit
	lines := strings.Split(blameOutput, "\n")

	commitMap := make(map[string]model.Commit)

	for _, line := range lines {
		if line == "" {
			continue
		}

		// Parse git blame output format
		parts := strings.Fields(line)
		if len(parts) < 4 {
			continue
		}

		hash := parts[0]
		if hash == "0000000000000000000000000000000000000000" {
			continue
		}

		if _, exists := commitMap[hash]; !exists {
			// Get commit details
			cmd := exec.Command("git", "show", "--format=%H|%an|%ae|%at|%s", "-s", hash)
			output, err := cmd.Output()
			if err != nil {
				continue
			}

			commitInfo := strings.TrimSpace(string(output))
			commitParts := strings.Split(commitInfo, "|")
			if len(commitParts) >= 5 {
				timestamp, err := strconv.ParseInt(commitParts[3], 10, 64)
				if err == nil {
					commit := model.Commit{
						Hash:      commitParts[0],
						Author:    commitParts[1],
						Email:     commitParts[2],
						Timestamp: time.Unix(timestamp, 0),
						Message:   commitParts[4],
					}
					commitMap[hash] = commit
				}
			}
		}
	}

	for _, commit := range commitMap {
		commits = append(commits, commit)
	}

	return model.History{
		Commits:     commits,
		ChangeCount: len(commits),
		LastChanged: h.getLastChanged(commits),
		Stability:   h.calculateStability(commits),
		ChurnRate:   h.calculateChurnRate(commits),
	}, nil
}

func (h *History) calculateOwnership(history model.History) model.Ownership {
	if len(history.Commits) == 0 {
		return model.Ownership{}
	}

	authorStats := make(map[string]model.Author)
	var primaryAuthor string
	maxCommits := 0

	for _, commit := range history.Commits {
		author, exists := authorStats[commit.Author]
		if !exists {
			author = model.Author{
				Name:        commit.Author,
				Email:       commit.Email,
				FirstCommit: commit.Timestamp,
			}
		}

		author.CommitCount++
		if commit.Timestamp.After(author.LastCommit) {
			author.LastCommit = commit.Timestamp
		}
		if commit.Timestamp.Before(author.FirstCommit) {
			author.FirstCommit = commit.Timestamp
		}

		authorStats[commit.Author] = author

		if author.CommitCount > maxCommits {
			maxCommits = author.CommitCount
			primaryAuthor = commit.Author
		}
	}

	return model.Ownership{
		PrimaryAuthor: primaryAuthor,
		AuthorStats:   authorStats,
		CommitCount:   len(history.Commits),
		LastModified:  history.LastChanged,
	}
}

func (h *History) getLastChanged(commits []model.Commit) time.Time {
	if len(commits) == 0 {
		return time.Time{}
	}

	latest := commits[0].Timestamp
	for _, commit := range commits {
		if commit.Timestamp.After(latest) {
			latest = commit.Timestamp
		}
	}
	return latest
}

func (h *History) calculateStability(commits []model.Commit) float64 {
	if len(commits) < 2 {
		return 1.0
	}

	// Simple stability calculation based on time between commits
	totalDays := 0.0
	for i := 1; i < len(commits); i++ {
		days := commits[i-1].Timestamp.Sub(commits[i].Timestamp).Hours() / 24
		totalDays += days
	}

	avgDays := totalDays / float64(len(commits)-1)
	if avgDays > 30 {
		return 1.0
	} else if avgDays > 7 {
		return 0.7
	} else if avgDays > 1 {
		return 0.3
	} else {
		return 0.1
	}
}

func (h *History) calculateChurnRate(commits []model.Commit) float64 {
	if len(commits) == 0 {
		return 0.0
	}

	// Calculate commits per day over the last 30 days
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	recentCommits := 0

	for _, commit := range commits {
		if commit.Timestamp.After(thirtyDaysAgo) {
			recentCommits++
		}
	}

	return float64(recentCommits) / 30.0
}
