package killwrite

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const (
	dirMode      = 0o700
	spaceDirName = "space"
	spaceName    = "killwrite"
	nameKey      = "name"
	pathKey      = "path"
)

type World struct {
	session *session
	dir     string
}

func (w *World) remember(
	ctx context.Context,
	scenario Scenario,
) (
	Scenario,
	error,
) {
	snap, err := w.settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("remember: %w", err)
	}
	scenario.Threads, scenario.Worktrees = len(snap.Threads), snap.OwnedFolders(gitExtension)
	return scenario, nil
}

func (w *World) finish(
	ctx context.Context,
	scenario Scenario,
	err error,
) (
	Scenario,
	error,
) {
	if err != nil {
		return Scenario{}, err
	}
	return w.remember(ctx, scenario)
}

func (w *World) root() string {
	return filepath.Join(w.dir, spaceDirName)
}

func (w *World) plainSpace(
	ctx context.Context,
) (
	Scenario,
	error,
) {
	if err := os.MkdirAll(w.root(), dirMode); err != nil {
		return Scenario{}, fmt.Errorf("plain space: %w", err)
	}
	var created struct {
		ID string `json:"id"`
	}
	body := map[string]string{nameKey: spaceName, pathKey: w.root()}
	if err := w.session.send(ctx, http.MethodPost, spacesPath, body, &created); err != nil {
		return Scenario{}, fmt.Errorf("plain space: %w", err)
	}
	return Scenario{Space: created.ID}, nil
}

func (w *World) settle(
	ctx context.Context,
	space string,
) (
	Snapshot,
	error,
) {
	return w.session.settled(ctx, space)
}

func (w *World) repoSpace(
	ctx context.Context,
) (
	Scenario,
	error,
) {
	scenario, err := w.plainSpace(ctx)
	if err != nil {
		return Scenario{}, err
	}
	repo, err := engine.BuildRepo(ctx, w.root(), engine.RepoSpec{Commits: 1})
	if err != nil {
		return Scenario{}, fmt.Errorf("repo space: %w", err)
	}
	add := action{ID: actionAddRepo, Values: map[string]string{pathKey: repo.Path, nameKey: spaceName}}
	if err = w.act(ctx, scenario.Space, add); err != nil {
		return Scenario{}, err
	}
	snap, err := w.settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("repo space: %w", err)
	}
	for _, folder := range snap.Folders {
		if folder.Owner == gitExtension && !folder.Detached {
			scenario.Repo = folder.ID
			return scenario, nil
		}
	}
	return Scenario{}, fmt.Errorf("repo space %s: %w", scenario.Space, ErrNoRepo)
}

func (w *World) worktreeSpace(
	ctx context.Context,
) (
	Scenario,
	error,
) {
	scenario, err := w.repoSpace(ctx)
	if err != nil {
		return Scenario{}, err
	}
	if err = w.act(ctx, scenario.Space, newBranchAction(scenario.Repo)); err != nil {
		return Scenario{}, err
	}
	snap, err := w.settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("worktree space: %w", err)
	}
	if len(snap.Threads) == 0 {
		return Scenario{}, fmt.Errorf("worktree space %s: %w", scenario.Space, ErrNoThread)
	}
	scenario.Thread, scenario.Worktree = snap.Threads[0].Thread, snap.Threads[0].Folder
	return scenario, nil
}

func (w *World) quiesce(
	ctx context.Context,
	space string,
) error {
	if _, err := w.settle(ctx, space); err != nil && w.session.alive(ctx) {
		return err
	}
	return nil
}
