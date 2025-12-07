package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var SearchFilesDefinition = ToolDefinition{
	Name: "search_in_files",
	Description: `Search for text patterns across files in the project.

Returns matching lines with file paths and line numbers. Supports plain text and regex patterns.
Useful for finding function definitions, variable usage, imports, TODOs, or any text across the codebase.`,
	InputSchema: SearchFilesInputSchema,
	Function:    SearchFiles,
}

type SearchFilesInput struct {
	Pattern         string   `json:"pattern" jsonschema_description:"The text or regex pattern to search for"`
	Path            string   `json:"path,omitempty" jsonschema_description:"Optional directory path to search in. Defaults to current directory."`
	FileExtensions  []string `json:"file_extensions,omitempty" jsonschema_description:"Optional list of file extensions to search (e.g., ['.go', '.txt']). Searches all files if not specified."`
	CaseSensitive   bool     `json:"case_sensitive,omitempty" jsonschema_description:"Whether search should be case-sensitive. Defaults to false."`
	UseRegex        bool     `json:"use_regex,omitempty" jsonschema_description:"Whether to treat pattern as a regular expression. Defaults to false (plain text search)."`
	ContextLines    int      `json:"context_lines,omitempty" jsonschema_description:"Number of lines to show before and after each match for context. Defaults to 0."`
	MaxResults      int      `json:"max_results,omitempty" jsonschema_description:"Maximum number of matches to return. Defaults to 100."`
}

var SearchFilesInputSchema = GenerateSchema[SearchFilesInput]()

type SearchMatch struct {
	File       string `json:"file"`
	LineNumber int    `json:"line_number"`
	Line       string `json:"line"`
	Context    []string `json:"context,omitempty"`
}

func SearchFiles(input json.RawMessage) (string, error) {
	searchInput := SearchFilesInput{}
	err := json.Unmarshal(input, &searchInput)
	if err != nil {
		return "", err
	}

	if searchInput.Pattern == "" {
		return "", fmt.Errorf("pattern cannot be empty")
	}

	// Set defaults
	searchPath := "."
	if searchInput.Path != "" {
		searchPath = searchInput.Path
	}

	maxResults := 100
	if searchInput.MaxResults > 0 {
		maxResults = searchInput.MaxResults
	}

	// Prepare search function
	var matcher func(string) bool
	if searchInput.UseRegex {
		flags := ""
		if !searchInput.CaseSensitive {
			flags = "(?i)"
		}
		re, err := regexp.Compile(flags + searchInput.Pattern)
		if err != nil {
			return "", fmt.Errorf("invalid regex pattern: %w", err)
		}
		matcher = re.MatchString
	} else {
		pattern := searchInput.Pattern
		if !searchInput.CaseSensitive {
			pattern = strings.ToLower(pattern)
			matcher = func(line string) bool {
				return strings.Contains(strings.ToLower(line), pattern)
			}
		} else {
			matcher = func(line string) bool {
				return strings.Contains(line, pattern)
			}
		}
	}

	// Directories to exclude
	excludeDirs := map[string]bool{
		".git":          true,
		"node_modules":  true,
		"vendor":        true,
		".idea":         true,
		".vscode":       true,
		"__pycache__":   true,
		".pytest_cache": true,
		"dist":          true,
		"build":         true,
	}

	var matches []SearchMatch
	matchCount := 0

	err = filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files we can't access
		}

		// Skip directories in exclude list
		if info.IsDir() {
			if excludeDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}

		// Filter by file extension if specified
		if len(searchInput.FileExtensions) > 0 {
			ext := filepath.Ext(path)
			found := false
			for _, allowedExt := range searchInput.FileExtensions {
				if ext == allowedExt {
					found = true
					break
				}
			}
			if !found {
				return nil
			}
		}

		// Search in file
		fileMatches, err := searchInFile(path, matcher, searchInput.ContextLines)
		if err != nil {
			return nil // Skip files we can't read
		}

		for _, match := range fileMatches {
			if matchCount >= maxResults {
				return filepath.SkipAll
			}
			matches = append(matches, match)
			matchCount++
		}

		return nil
	})

	if err != nil && err != filepath.SkipAll {
		return "", err
	}

	if len(matches) == 0 {
		return "No matches found.", nil
	}

	// Format results
	result := fmt.Sprintf("Found %d match(es):\n\n", len(matches))
	for _, match := range matches {
		result += fmt.Sprintf("%s:%d: %s\n", match.File, match.LineNumber, strings.TrimSpace(match.Line))
		if len(match.Context) > 0 {
			for _, contextLine := range match.Context {
				result += fmt.Sprintf("  %s\n", strings.TrimSpace(contextLine))
			}
		}
		result += "\n"
	}

	if matchCount >= maxResults {
		result += fmt.Sprintf("(Limited to %d results. Use max_results parameter to see more.)\n", maxResults)
	}

	return result, nil
}

func searchInFile(path string, matcher func(string) bool, contextLines int) ([]SearchMatch, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	var matches []SearchMatch

	for i, line := range lines {
		if matcher(line) {
			match := SearchMatch{
				File:       path,
				LineNumber: i + 1,
				Line:       line,
			}

			// Add context lines if requested
			if contextLines > 0 {
				context := []string{}
				start := i - contextLines
				if start < 0 {
					start = 0
				}
				end := i + contextLines + 1
				if end > len(lines) {
					end = len(lines)
				}

				for j := start; j < end; j++ {
					if j != i {
						context = append(context, lines[j])
					}
				}
				match.Context = context
			}

			matches = append(matches, match)
		}
	}

	return matches, nil
}
