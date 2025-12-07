package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

var GitStatusDefinition = ToolDefinition{
	Name: "git_status",
	Description: `Check the status of the git repository.

Shows which files have been modified, added, or deleted, and which changes are staged for commit.

Use this to see what changes are present before committing.
`,
	InputSchema: GitStatusInputSchema,
	Function:    GitStatus,
}

type GitStatusInput struct {
	// No parameters needed for git status
}

var GitStatusInputSchema = GenerateSchema[GitStatusInput]()

func GitStatus(input json.RawMessage) (string, error) {
	// Check if we're in a git repository
	checkCmd := exec.Command("git", "rev-parse", "--git-dir")
	if err := checkCmd.Run(); err != nil {
		return "", fmt.Errorf("not a git repository (or any of the parent directories)")
	}

	// Get detailed status
	statusCmd := exec.Command("git", "status")
	output, err := statusCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get git status: %s\n%s", err.Error(), string(output))
	}

	return string(output), nil
}
