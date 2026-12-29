package world

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
)

const (
	ProviderKey      = "provider"
	ProviderClaude   = "claude"
	enablePathFmt    = "/v1/extensions/%s/enable"
	ExtensionPathFmt = "/v1/extensions/%s"
	branchName       = "killwrite-branch"
	folderIDKey      = "folder"
	footerExtKey     = "ext"
	footerNewThread  = "git.new-thread"
	footerSubmitKey  = "submit"
	footerValuesKey  = "values"
	footersKey       = "footers"
	IdKey            = "id"
	levelKey         = "permissionLevel"
	UnknownLevel     = "none-such"
	whereKey         = "where"
	whereNew         = "new-branch"
	dirMode          = 0o700
	spaceDirName     = "space"
	spaceName        = "killwrite"
	NameKey          = "name"
	pathKey          = "path"
)

var (
	ErrNoOwnedFolder  = errors.New("killwrite: the extension owns no folder in the space")
	ErrNotPending     = errors.New("killwrite: the seeded thread is not pending")
	ErrNotProvisioned = errors.New("killwrite: the seeded thread was not provisioned")
	ErrNotRefused     = errors.New("killwrite: a request that names no permission level of its provider was taken")
)

type World struct {
	Session *session.Session
	Dir     string
}

func (w *World) Remember(
	ctx context.Context,
	scenario Scenario,
) (
	Scenario,
	error,
) {
	snap, err := w.Settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("remember: %w", err)
	}
	scenario.Threads, scenario.Worktrees = len(snap.Threads), snap.OwnedFolders(GitExtension)
	return scenario, nil
}

func (w *World) root() string {
	return filepath.Join(w.Dir, spaceDirName)
}

func (w *World) PlainSpace(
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
	body := map[string]string{NameKey: spaceName, pathKey: w.root()}
	if err := w.Session.Send(ctx, http.MethodPost, session.SpacesPath, body, &created); err != nil {
		return Scenario{}, fmt.Errorf("plain space: %w", err)
	}
	return Scenario{Space: created.ID}, nil
}

func (w *World) Settle(
	ctx context.Context,
	space string,
) (
	snapshot.Snapshot,
	error,
) {
	return w.Session.Settled(ctx, space)
}

func (w *World) RepoSpace(
	ctx context.Context,
) (
	Scenario,
	error,
) {
	scenario, err := w.PlainSpace(ctx)
	if err != nil {
		return Scenario{}, err
	}
	repo, err := stage.BuildRepo(ctx, w.root(), stage.RepoSpec{Commits: 1})
	if err != nil {
		return Scenario{}, fmt.Errorf("repo space: %w", err)
	}
	add := action{Extension: GitExtension, ID: actionAddRepo, Values: map[string]string{pathKey: repo.Path, NameKey: spaceName}}
	if err = w.Act(ctx, scenario.Space, add); err != nil {
		return Scenario{}, err
	}
	snap, err := w.Settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("repo space: %w", err)
	}
	for _, folder := range snap.Folders {
		if folder.Owner == GitExtension && !folder.Detached {
			scenario.Repo = folder.ID
			return scenario, nil
		}
	}
	return Scenario{}, fmt.Errorf("repo space %s: %w", scenario.Space, ErrNoRepo)
}

func (w *World) WorktreeSpace(
	ctx context.Context,
) (
	Scenario,
	error,
) {
	scenario, err := w.RepoSpace(ctx)
	if err != nil {
		return Scenario{}, err
	}
	scenario.Thread = uuid.NewString()
	if err = w.StartBranch(ctx, scenario.Space, scenario.Repo, scenario.Thread); err != nil {
		return Scenario{}, err
	}
	snap, err := w.Settle(ctx, scenario.Space)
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

func (w *World) Quiesce(
	ctx context.Context,
	space string,
) error {
	if _, err := w.Settle(ctx, space); err != nil && w.Session.Alive(ctx) {
		return err
	}
	return nil
}

func (w *World) Act(
	ctx context.Context,
	space string,
	request action,
) error {
	request.Origin, request.SpaceID = originUser, space
	if err := w.Session.Send(ctx, http.MethodPost, fmt.Sprintf(actionPathFmt, request.Extension), request, nil); err != nil {
		return fmt.Errorf("act %s: %w", request.ID, err)
	}
	return nil
}

func (w *World) InstallPackage(
	ctx context.Context,
	subject manifest.Subject,
) error {
	body := map[string]string{pathKey: subject.Package}
	return w.Session.Send(ctx, http.MethodPost, session.ExtensionsPath, body, nil)
}

func (w *World) ensureOn(
	ctx context.Context,
	subject manifest.Subject,
) (
	err error,
) {
	snap, err := w.Session.Snapshot(ctx, "")
	if err != nil {
		return err
	}
	if _, installed := snap.Extension(subject.ID); !installed {
		if err = w.InstallPackage(ctx, subject); err != nil {
			return fmt.Errorf("ensure on %s: %w", subject.ID, err)
		}
	}
	return w.Session.Send(ctx, http.MethodPost, fmt.Sprintf(enablePathFmt, subject.ID), nil, nil)
}

func (w *World) EnsureOff(
	ctx context.Context,
	subject manifest.Subject,
) (
	err error,
) {
	snap, err := w.Session.Snapshot(ctx, "")
	if err != nil {
		return err
	}
	if _, installed := snap.Extension(subject.ID); !installed {
		return nil
	}
	return w.Session.Send(ctx, http.MethodDelete, fmt.Sprintf(ExtensionPathFmt, subject.ID), nil, nil)
}

func (w *World) OwnedThread(
	ctx context.Context,
	subject manifest.Subject,
) (
	Scenario,
	error,
) {
	scenario, err := w.PlainSpace(ctx)
	if err != nil {
		return Scenario{}, err
	}
	if err = w.ensureOn(ctx, subject); err != nil {
		return Scenario{}, err
	}
	if err = w.Act(ctx, scenario.Space, action{Extension: subject.ID, ID: actionCreate}); err != nil {
		return Scenario{}, err
	}
	snap, err := w.Settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("owned thread: %w", err)
	}
	owned, found := snap.OwnedFolder(subject.ID)
	if !found {
		return Scenario{}, fmt.Errorf("owned thread: %s in %s: %w", subject.ID, scenario.Space, ErrNoOwnedFolder)
	}
	scenario.Source, scenario.Thread = owned.ID, uuid.NewString()
	if err = w.CreateThread(ctx, scenario.Space, scenario.Thread, owned.ID); err != nil {
		return Scenario{}, err
	}
	return w.Remember(ctx, scenario)
}

func (w *World) CreateThread(
	ctx context.Context,
	space string,
	thread string,
	folder string,
) error {
	body := map[string]string{IdKey: thread, ProviderKey: ProviderClaude}
	if folder != "" {
		body[folderIDKey] = folder
	}
	return w.Session.Send(ctx, http.MethodPost, fmt.Sprintf(session.ThreadsPathFmt, space), body, nil)
}

func (w *World) CreateRefusedThread(
	ctx context.Context,
	space string,
	thread string,
) error {
	body := map[string]string{IdKey: thread, ProviderKey: ProviderClaude, levelKey: UnknownLevel}
	err := w.Session.Send(ctx, http.MethodPost, fmt.Sprintf(session.ThreadsPathFmt, space), body, nil)
	var answered *session.StatusError
	switch {
	case err == nil:
		return ErrNotRefused
	case errors.As(err, &answered) && answered.Status == http.StatusBadRequest:
		return nil
	default:
		return fmt.Errorf("refused thread: %w", err)
	}
}

func (w *World) StartBranch(
	ctx context.Context,
	space string,
	repo string,
	thread string,
) error {
	footer := map[string]any{
		footerExtKey:    GitExtension,
		footerSubmitKey: footerNewThread,
		footerValuesKey: map[string]string{whereKey: whereNew, NameKey: branchName},
	}
	body := map[string]any{IdKey: thread, ProviderKey: ProviderClaude, folderIDKey: repo, footersKey: []any{footer}}
	if err := w.Session.Send(ctx, http.MethodPost, fmt.Sprintf(session.ThreadsPathFmt, space), body, nil); err != nil {
		return fmt.Errorf("start branch: %w", err)
	}
	return nil
}

func (w *World) Provisioned(
	ctx context.Context,
	scenario Scenario,
) error {
	err := session.Until(ctx, func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		snap, err := w.Session.Snapshot(ctx, scenario.Space)
		return snap.Provisioned(scenario.Thread), err
	})
	if err != nil {
		return fmt.Errorf("thread %s: %w: %w", scenario.Thread, ErrNotProvisioned, err)
	}
	return nil
}

func (w *World) Pending(
	ctx context.Context,
	scenario Scenario,
) (
	Scenario,
	error,
) {
	snap, err := w.Settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("pending: %w", err)
	}
	if record, found := snap.Record(scenario.Thread); !found || !record.Pending() {
		return Scenario{}, fmt.Errorf("thread %s phase %q: %w", scenario.Thread, record.Phase, ErrNotPending)
	}
	return w.Remember(ctx, scenario)
}

func (w *World) Totals(
	ctx context.Context,
) (
	totals Totals,
	err error,
) {
	all, err := w.Session.Snapshot(ctx, "")
	if err != nil {
		return Totals{}, fmt.Errorf("totals: %w", err)
	}
	totals.Spaces = len(all.Spaces)
	for _, space := range all.Spaces {
		snap, err := w.Settle(ctx, space)
		if err != nil {
			return Totals{}, fmt.Errorf("totals: space %s: %w", space, err)
		}
		if err = snap.Faults(); err != nil {
			return Totals{}, fmt.Errorf("totals: space %s: %w", space, err)
		}
		totals.Folders += len(snap.Folders)
		totals.Threads += len(snap.Threads)
		totals.Records += len(snap.Records)
	}
	return totals, nil
}
