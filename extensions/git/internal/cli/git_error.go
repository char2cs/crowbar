package cli

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const hintPrefix = "hint:"

type GitError struct {
	Op       string
	ExitCode int
	Message  string
}

func (e *GitError) Error() string {
	return fmt.Sprintf("%s: exit %d: %s", e.Op, e.ExitCode, e.Message)
}

func (e *GitError) Detail() string {
	var lines []string
	for line := range strings.SplitSeq(e.Message, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, hintPrefix) {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func (e *GitError) Explain() string {
	return problem.GitSentence(e.Message)
}

func RequireSuccess(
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
