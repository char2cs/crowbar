package worktree

import (
	"fmt"
	"strings"
)

const (
	staleUsedByMessage = "already used by worktree"
	staleCheckedOut    = "is already checked out"
	alreadyExists      = "already exists"
	alreadyCheckedOut  = "already checked out"
)

type GitError struct {
	Op       string
	ExitCode int
	Message  string
}

func (e *GitError) Error() string {
	return fmt.Sprintf("%s: exit %d: %s", e.Op, e.ExitCode, e.Message)
}

func (e *GitError) isStaleConflict() bool {
	return strings.Contains(e.Message, staleUsedByMessage) ||
		strings.Contains(e.Message, staleCheckedOut)
}

func (e *GitError) isBranchTaken() bool {
	message := strings.ToLower(e.Message)
	return strings.Contains(message, alreadyExists) ||
		strings.Contains(message, alreadyCheckedOut) ||
		strings.Contains(message, staleUsedByMessage)
}

func requireSuccess(
	op string,
	result Result,
) error {
	if result.ExitCode == 0 {
		return nil
	}
	message := strings.TrimSpace(result.Stderr)
	if message == "" {
		message = strings.TrimSpace(result.Stdout)
	}
	return &GitError{Op: op, ExitCode: result.ExitCode, Message: message}
}
