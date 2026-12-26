package space

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	repoDirMode = 0o700
	gitName     = "extkit"
	gitEmail    = "extkit@crowbar.invalid"
)

var ErrRepoEscape = errors.New("extkit: repo path leaves the space root")

func gitEnv() []string {
	return append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME="+gitName,
		"GIT_AUTHOR_EMAIL="+gitEmail,
		"GIT_COMMITTER_NAME="+gitName,
		"GIT_COMMITTER_EMAIL="+gitEmail,
	)
}

func createRepos(
	ctx context.Context,
	root string,
	repos []string,
) error {
	for _, repo := range repos {
		if !filepath.IsLocal(repo) {
			return fmt.Errorf("repo %s: %w", repo, ErrRepoEscape)
		}
		if err := createRepo(ctx, filepath.Join(root, repo)); err != nil {
			return fmt.Errorf("repo %s: %w", repo, err)
		}
	}
	return nil
}

func createRepo(
	ctx context.Context,
	dir string,
) error {
	if err := os.MkdirAll(dir, repoDirMode); err != nil {
		return err
	}
	initial := exec.CommandContext(ctx, "git", "init", "-q", "-b", "main")
	commit := exec.CommandContext(ctx, "git", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "init")
	for _, command := range []*exec.Cmd{initial, commit} {
		command.Dir, command.Env = dir, gitEnv()
		if output, err := command.CombinedOutput(); err != nil {
			return fmt.Errorf("git: %w: %s", err, strings.TrimSpace(string(output)))
		}
	}
	return nil
}
