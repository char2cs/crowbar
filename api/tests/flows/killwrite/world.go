package killwrite

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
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
	repo, err := stage.BuildRepo(ctx, w.root(), stage.RepoSpec{Commits: 1})
	if err != nil {
		return Scenario{}, fmt.Errorf("repo space: %w", err)
	}
	add := action{Extension: gitExtension, ID: actionAddRepo, Values: map[string]string{pathKey: repo.Path, nameKey: spaceName}}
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
	scenario.Thread = uuid.NewString()
	if err = w.startBranch(ctx, scenario.Space, scenario.Repo, scenario.Thread); err != nil {
		return Scenario{}, err
	}
	snap, err := w.settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("worktree space: %w", err)
	}
	placement, found := snap.Thread(scenario.Thread)
	if !found {
		return Scenario{}, fmt.Errorf("worktree space %s: %w", scenario.Space, ErrNoThread)
	}
	scenario.Worktree = placement.Folder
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

func (w *World) act(
	ctx context.Context,
	space string,
	request action,
) error {
	request.Origin, request.SpaceID = originUser, space
	if err := w.session.send(ctx, http.MethodPost, fmt.Sprintf(actionPathFmt, request.Extension), request, nil); err != nil {
		return fmt.Errorf("act %s: %w", request.ID, err)
	}
	return nil
}

func (w *World) installPackage(
	ctx context.Context,
	subject extkit.RerunSubject,
) error {
	body := map[string]string{pathKey: subject.Package}
	return w.session.send(ctx, http.MethodPost, extensionsPath, body, nil)
}

func (w *World) ensureOn(
	ctx context.Context,
	subject extkit.RerunSubject,
) (
	err error,
) {
	snap, err := w.session.snapshot(ctx, "")
	if err != nil {
		return err
	}
	if _, installed := snap.Extension(subject.ID); !installed {
		if err = w.installPackage(ctx, subject); err != nil {
			return fmt.Errorf("ensure on %s: %w", subject.ID, err)
		}
	}
	return w.session.send(ctx, http.MethodPost, fmt.Sprintf(enablePathFmt, subject.ID), nil, nil)
}

func (w *World) ensureOff(
	ctx context.Context,
	subject extkit.RerunSubject,
) (
	err error,
) {
	snap, err := w.session.snapshot(ctx, "")
	if err != nil {
		return err
	}
	if _, installed := snap.Extension(subject.ID); !installed {
		return nil
	}
	return w.session.send(ctx, http.MethodDelete, fmt.Sprintf(extensionPathFmt, subject.ID), nil, nil)
}

func (w *World) ownedThread(
	ctx context.Context,
	subject extkit.RerunSubject,
) (
	Scenario,
	error,
) {
	scenario, err := w.plainSpace(ctx)
	if err != nil {
		return Scenario{}, err
	}
	if err = w.ensureOn(ctx, subject); err != nil {
		return Scenario{}, err
	}
	if err = w.act(ctx, scenario.Space, action{Extension: subject.ID, ID: actionCreate}); err != nil {
		return Scenario{}, err
	}
	snap, err := w.settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("owned thread: %w", err)
	}
	owned, found := snap.OwnedFolder(subject.ID)
	if !found {
		return Scenario{}, fmt.Errorf("owned thread: %s in %s: %w", subject.ID, scenario.Space, ErrNoOwnedFolder)
	}
	scenario.Source, scenario.Thread = owned.ID, uuid.NewString()
	if err = w.createThread(ctx, scenario.Space, scenario.Thread, owned.ID); err != nil {
		return Scenario{}, err
	}
	return w.remember(ctx, scenario)
}

func (w *World) createThread(
	ctx context.Context,
	space string,
	thread string,
	folder string,
) error {
	body := map[string]string{idKey: thread, providerKey: providerClaude}
	if folder != "" {
		body[folderIDKey] = folder
	}
	return w.session.send(ctx, http.MethodPost, fmt.Sprintf(threadsPathFmt, space), body, nil)
}

func (w *World) startBranch(
	ctx context.Context,
	space string,
	repo string,
	thread string,
) error {
	footer := map[string]any{
		footerExtKey:    gitExtension,
		footerSubmitKey: footerNewThread,
		footerValuesKey: map[string]string{whereKey: whereNew, nameKey: branchName},
	}
	body := map[string]any{idKey: thread, providerKey: providerClaude, folderIDKey: repo, footersKey: []any{footer}}
	if err := w.session.send(ctx, http.MethodPost, fmt.Sprintf(threadsPathFmt, space), body, nil); err != nil {
		return fmt.Errorf("start branch: %w", err)
	}
	return nil
}

func (w *World) pending(
	ctx context.Context,
	scenario Scenario,
) (
	Scenario,
	error,
) {
	snap, err := w.settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("pending: %w", err)
	}
	if record, found := snap.Record(scenario.Thread); !found || !record.Pending() {
		return Scenario{}, fmt.Errorf("thread %s phase %q: %w", scenario.Thread, record.Phase, ErrNotPending)
	}
	return w.remember(ctx, scenario)
}
