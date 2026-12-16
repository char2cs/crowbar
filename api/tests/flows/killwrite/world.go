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
	session  *session
	config   Config
	dir      string
	root     string
	Space    string
	Repo     string
	Worktree string
	Thread   string
	Source   string
	Target   string

	knownThreads int
	knownFolders int
}

func (w *World) remember(
	ctx context.Context,
) error {
	snap, err := w.settle(ctx)
	if err != nil {
		return fmt.Errorf("remember: %w", err)
	}
	w.knownThreads, w.knownFolders = len(snap.Threads), snap.OwnedFolders(gitExtension)
	return nil
}

func (w *World) plainSpace(
	ctx context.Context,
) (
	err error,
) {
	w.root = filepath.Join(w.dir, spaceDirName)
	if err = os.MkdirAll(w.root, dirMode); err != nil {
		return fmt.Errorf("plain space: %w", err)
	}
	var created struct {
		ID string `json:"id"`
	}
	body := map[string]string{nameKey: spaceName, pathKey: w.root}
	if err = w.session.send(ctx, http.MethodPost, spacesPath, body, &created); err != nil {
		return fmt.Errorf("plain space: %w", err)
	}
	w.Space = created.ID
	return nil
}

func (w *World) settle(
	ctx context.Context,
) (
	snap Snapshot,
	err error,
) {
	return w.session.settled(ctx, w.Space)
}

func (w *World) repoSpace(
	ctx context.Context,
) (
	err error,
) {
	if err = w.plainSpace(ctx); err != nil {
		return err
	}
	repo, err := engine.BuildRepo(ctx, w.root, engine.RepoSpec{Commits: 1})
	if err != nil {
		return fmt.Errorf("repo space: %w", err)
	}
	if err = w.act(ctx, action{ID: actionAddRepo, Values: map[string]string{pathKey: repo.Path, nameKey: spaceName}}); err != nil {
		return err
	}
	snap, err := w.settle(ctx)
	if err != nil {
		return fmt.Errorf("repo space: %w", err)
	}
	for _, folder := range snap.Folders {
		if folder.Owner == gitExtension && !folder.Detached {
			w.Repo = folder.ID
			return nil
		}
	}
	return fmt.Errorf("repo space %s: %w", w.Space, ErrNoRepo)
}

func (w *World) worktreeSpace(
	ctx context.Context,
) (
	err error,
) {
	if err = w.repoSpace(ctx); err != nil {
		return err
	}
	if err = w.act(ctx, newBranchAction(w.Repo)); err != nil {
		return err
	}
	snap, err := w.settle(ctx)
	if err != nil {
		return fmt.Errorf("worktree space: %w", err)
	}
	if len(snap.Threads) == 0 {
		return fmt.Errorf("worktree space %s: %w", w.Space, ErrNoThread)
	}
	w.Thread, w.Worktree = snap.Threads[0].Thread, snap.Threads[0].Folder
	return nil
}
