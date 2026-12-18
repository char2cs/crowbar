package branch

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	localRefPrefix = "refs/heads/"
	missingExit    = 1
)

type Tips struct {
	Git Git
}

func (t Tips) LocalTip(
	repo string,
	branch string,
) (
	sha string,
	err error,
) {
	result, err := t.Git.Run(repo, "rev-parse", "--verify", "--quiet", localRefPrefix+branch)
	if err != nil {
		return "", fmt.Errorf("branchimport: rev-parse %s: %w", branch, err)
	}
	if result.ExitCode == missingExit && strings.TrimSpace(result.Stdout) == "" {
		return "", nil
	}
	if err = cli.RequireSuccess("rev-parse", result); err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}
