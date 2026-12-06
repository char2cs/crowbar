package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	repoDirName   = "repo"
	originDirName = "origin.git"
	fileMode      = 0o600
	commitFileFmt = "file-%d.txt"
	commitBodyFmt = "commit %d\n"
	commitMsgFmt  = "commit %d"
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
	if err = os.MkdirAll(repo.Path, dirMode); err != nil {
		return Repo{}, fmt.Errorf("build repo: create %s: %w", repo.Path, err)
	}
	if err = stepInit.run(ctx, repo.Path, ""); err != nil {
		return Repo{}, err
	}
	if err = commitAll(ctx, repo.Path, spec.Commits); err != nil {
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

func commitAll(
	ctx context.Context,
	dir string,
	count int,
) error {
	for n := 1; n <= count; n++ {
		name := fmt.Sprintf(commitFileFmt, n)
		body := []byte(fmt.Sprintf(commitBodyFmt, n))
		if err := os.WriteFile(filepath.Join(dir, name), body, fileMode); err != nil {
			return fmt.Errorf("commit %d: write %s: %w", n, name, err)
		}
		if err := stepAdd.run(ctx, dir, ""); err != nil {
			return err
		}
		if err := stepCommit.run(ctx, dir, fmt.Sprintf(commitMsgFmt, n)); err != nil {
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
		if err := step.run(ctx, repo.Path, ""); err != nil {
			return err
		}
	}
	return nil
}
