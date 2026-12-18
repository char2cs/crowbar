package integrate

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/repo"
)

type restorer struct {
	git   repo.Git
	files Files
}

func (r restorer) LeaveAsFound(dir string) error {
	gitDir := r.gitDir(dir)
	for _, step := range abortSteps() {
		if _, err := r.files.Stat(filepath.Join(gitDir, step.marker)); err == nil {
			return r.run(dir, step.args)
		}
	}
	return nil
}

func (r restorer) run(
	dir string,
	args []string,
) error {
	result, err := r.git.Run(dir, args...)
	if err != nil {
		return fmt.Errorf("integrate: %s: %w", args[0], err)
	}
	return cli.RequireSuccess(strings.Join(args, " "), result)
}

func (r restorer) gitDir(dir string) string {
	result, err := r.git.Run(dir, "rev-parse", "--git-dir")
	if err != nil || result.ExitCode != 0 {
		return filepath.Join(dir, ".git")
	}
	path := strings.TrimSpace(result.Stdout)
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(dir, path)
}

func abortSteps() []abortStep {
	return []abortStep{
		{marker: "rebase-merge", args: []string{"rebase", "--abort"}},
		{marker: "rebase-apply", args: []string{"rebase", "--abort"}},
		{marker: "SQUASH_HEAD", args: []string{"reset", "--merge"}},
		{marker: "MERGE_HEAD", args: []string{"merge", "--abort"}},
		{marker: "SQUASH_MSG", args: []string{"reset", "--merge"}},
	}
}
