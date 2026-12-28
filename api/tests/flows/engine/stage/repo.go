package stage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage/bigtree"
)

const (
	repoDirName   = "repo"
	originDirName = "origin.git"
	FileMode      = 0o600
	commitFileFmt = "file-%d.txt"
	commitBodyFmt = "commit %d\n"
	commitMsgFmt  = "commit %d"
	linkedHook    = ".git/hooks/post-checkout"
	hookMode      = 0o700
	linkedHookFmt = `#!/bin/sh
[ "$(git rev-parse --git-dir)" != "$(git rev-parse --git-common-dir)" ] || exit 0
added=$(yes 'one changed line, as long as the lines of an ordinary source file usually are, or a bit longer' | head -n %d)
git ls-files -- 'g*/f*.txt' | head -n %d | while IFS= read -r file; do printf '%%s\n' "$added" >>"$file"; done
`
)

var (
	ErrNegativeCommits = errors.New("engine: negative commit count")
	ErrOriginNoCommits = errors.New("engine: origin needs at least one commit")
)

type Repo struct {
	Path   string
	Origin string
}

func BuildRepo(
	ctx context.Context,
	parent string,
	spec RepoSpec,
) (
	repo Repo,
	err error,
) {
	if spec.Commits < 0 {
		return Repo{}, fmt.Errorf("build repo: %d commits: %w", spec.Commits, ErrNegativeCommits)
	}
	if spec.Origin && spec.Commits == 0 {
		return Repo{}, fmt.Errorf("build repo: %w", ErrOriginNoCommits)
	}
	repo = Repo{Path: filepath.Join(parent, repoDirName)}
	if err = os.MkdirAll(repo.Path, sandbox.DirMode); err != nil {
		return Repo{}, fmt.Errorf("build repo: create %s: %w", repo.Path, err)
	}
	if err = stepInit.Run(ctx, repo.Path, ""); err != nil {
		return Repo{}, err
	}
	if err = populate(ctx, repo.Path, spec); err != nil {
		return Repo{}, err
	}
	if !spec.Origin {
		return repo, nil
	}
	repo.Origin = filepath.Join(parent, originDirName)
	if err = attachOrigin(ctx, repo); err != nil {
		return Repo{}, err
	}
	return repo, nil
}

func populate(
	ctx context.Context,
	dir string,
	spec RepoSpec,
) error {
	if spec.Tree == (bigtree.Shape{}) {
		return commitAll(ctx, dir, spec.Commits)
	}
	if err := bigtree.Plant(dir, spec.Tree); err != nil {
		return err
	}
	if err := commitAll(ctx, dir, spec.Commits); err != nil {
		return err
	}
	if err := stepLeaveMain.Run(ctx, dir, ""); err != nil {
		return err
	}
	if err := bigtree.PlantUntracked(dir); err != nil {
		return err
	}
	return changeLinkedWorktrees(dir, spec.Changed, max(spec.Lines, 1))
}

func changeLinkedWorktrees(
	dir string,
	files int,
	lines int,
) error {
	if files == 0 {
		return nil
	}
	hook := filepath.Join(dir, linkedHook)
	if err := os.WriteFile(hook, []byte(fmt.Sprintf(linkedHookFmt, lines, files)), hookMode); err != nil {
		return fmt.Errorf("build repo: write %s: %w", hook, err)
	}
	return nil
}

func commitAll(
	ctx context.Context,
	dir string,
	count int,
) error {
	for n := 1; n <= count; n++ {
		name := fmt.Sprintf(commitFileFmt, n)
		body := []byte(fmt.Sprintf(commitBodyFmt, n))
		if err := os.WriteFile(filepath.Join(dir, name), body, FileMode); err != nil {
			return fmt.Errorf("commit %d: write %s: %w", n, name, err)
		}
		if err := stepAdd.Run(ctx, dir, ""); err != nil {
			return err
		}
		if err := stepCommit.Run(ctx, dir, fmt.Sprintf(commitMsgFmt, n)); err != nil {
			return err
		}
	}
	return nil
}

func attachOrigin(
	ctx context.Context,
	repo Repo,
) error {
	steps := []gitStep{stepBareInit, stepRemoteAdd, stepPush}
	for _, step := range steps {
		if err := step.Run(ctx, repo.Path, ""); err != nil {
			return err
		}
	}
	return nil
}
