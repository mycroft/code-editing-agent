package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

var CommitChangesDefinition = ToolDefinition{
	Name: "commit_changes",
	Description: `Commit code changes to the git repository.

This tool stages and commits changes to git. You can optionally specify files to commit (otherwise all changes will be staged).

Use this after making code changes to save them to version control.
`,
	InputSchema: CommitChangesInputSchema,
	Function:    CommitChanges,
}

type CommitChangesInput struct {
	Message string   `json:"message" jsonschema_description:"The commit message describing the changes"`
	Files   []string `json:"files,omitempty" jsonschema_description:"Optional list of specific files to commit. If empty, all changes will be staged and committed."`
}

var CommitChangesInputSchema = GenerateSchema[CommitChangesInput]()

func CommitChanges(input json.RawMessage) (string, error) {
	commitInput := CommitChangesInput{}
	err := json.Unmarshal(input, &commitInput)
	if err != nil {
		return "", err
	}

	if commitInput.Message == "" {
		return "", fmt.Errorf("commit message is required")
	}

	// Check if we're in a git repository
	checkCmd := exec.Command("git", "rev-parse", "--git-dir")
	if err := checkCmd.Run(); err != nil {
		return "", fmt.Errorf("not a git repository (or any of the parent directories)")
	}

	// Stage files
	var addCmd *exec.Cmd
	if len(commitInput.Files) > 0 {
		// Stage specific files
		args := append([]string{"add"}, commitInput.Files...)
		addCmd = exec.Command("git", args...)
	} else {
		// Stage all changes
		addCmd = exec.Command("git", "add", "-A")
	}

	output, err := addCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to stage files: %s\n%s", err.Error(), string(output))
	}

	// Check if there are changes to commit
	statusCmd := exec.Command("git", "diff", "--cached", "--quiet")
	if err := statusCmd.Run(); err == nil {
		// Exit code 0 means no changes staged
		return "No changes to commit", nil
	}

	// Commit the changes
	commitCmd := exec.Command("git", "commit", "-m", commitInput.Message)
	output, err = commitCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to commit changes: %s\n%s", err.Error(), string(output))
	}

	// Get the commit hash
	hashCmd := exec.Command("git", "rev-parse", "--short", "HEAD")
	hashOutput, err := hashCmd.Output()
	if err != nil {
		return string(output), nil // Return commit output even if we can't get hash
	}

	commitHash := strings.TrimSpace(string(hashOutput))

	// Get stats about the commit
	statsCmd := exec.Command("git", "show", "--stat", "--oneline", "HEAD")
	statsOutput, err := statsCmd.Output()
	if err == nil {
		return fmt.Sprintf("Successfully committed changes!\n\nCommit: %s\n%s", commitHash, string(statsOutput)), nil
	}

	return fmt.Sprintf("Successfully committed changes!\n\nCommit: %s\n%s", commitHash, string(output)), nil
}
