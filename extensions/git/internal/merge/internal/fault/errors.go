package fault

import (
	"errors"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	ExitFailure = 1
	exitFatal   = 128
)

var (
	ErrConflict        = errors.New("git: conflict")
	ErrNothingToCommit = errors.New("git: nothing_to_commit")
	ErrDirtyTree       = errors.New("git: dirty_tree")
	ErrNonFastForward  = errors.New("git: non_fast_forward")
)

func MatchRules(
	exitCode int,
	output string,
) error {
	lowered := strings.ToLower(output)
	switch exitCode {
	case ExitFailure:
		return matchFailure(lowered)
	case exitFatal:
		return matchFatal(lowered)
	}
	return nil
}

func matchFailure(output string) error {
	switch {
	case strings.Contains(output, "conflict"):
		return ErrConflict
	case strings.Contains(output, "nothing to commit"):
		return ErrNothingToCommit
	case strings.Contains(output, "not possible to fast-forward"):
		return ErrNonFastForward
	}
	return matchDirty(output)
}

func matchFatal(output string) error {
	if strings.Contains(output, "refusing to merge unrelated histories") {
		return ErrNonFastForward
	}
	return matchDirty(output)
}

func matchDirty(output string) error {
	if strings.Contains(output, "your local changes") || strings.Contains(output, "please commit or stash") {
		return ErrDirtyTree
	}
	return nil
}

func Classify(
	op string,
	result cli.Result,
) error {
	base := cli.RequireSuccess(op, result)
	if base == nil {
		return nil
	}
	sentinel := MatchRules(result.ExitCode, result.Stderr+result.Stdout)
	if sentinel == nil {
		return base
	}
	return fmt.Errorf("%w: %w", sentinel, base)
}
