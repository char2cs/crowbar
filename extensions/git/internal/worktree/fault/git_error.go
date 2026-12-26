package fault

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

const (
	staleUsedByMessage = "already used by worktree"
	staleCheckedOut    = "is already checked out"
	alreadyExists      = "already exists"
	alreadyCheckedOut  = "already checked out"
	notAWorktree       = "is not a working tree"
)

type GitError struct {
	Op       string
	ExitCode int
	Message  string
}

func (e *GitError) Error() string {
	return fmt.Sprintf("%s: exit %d: %s", e.Op, e.ExitCode, e.Message)
}

func (e *GitError) IsStaleConflict() bool {
	return strings.Contains(e.Message, staleUsedByMessage) ||
		strings.Contains(e.Message, staleCheckedOut)
}

func (e *GitError) IsBranchTaken() bool {
	message := strings.ToLower(e.Message)
	return strings.Contains(message, alreadyExists) ||
		strings.Contains(message, alreadyCheckedOut) ||
		strings.Contains(message, staleUsedByMessage)
}

func (e *GitError) IsNotWorktree() bool {
	return strings.Contains(e.Message, notAWorktree)
}

func (e *GitError) Explain() string {
	return problem.GitSentence(e.Message)
}

func RequireSuccess(
	op string,
	result port.Result,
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
