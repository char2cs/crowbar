package legacyhome

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyhome/placementlog"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot/classifier"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	WorkspaceDBFile = "workspace.db"
	chatEventsFile  = "agent_chat.db"
	treeEventsFile  = "tree.db"
)

type space struct {
	snapshot snapshot.Snapshot
	read     bool
}

func NewSpace() snapshot.Source {
	return &space{}
}

func (s *space) Snapshot(
	ctx context.Context,
	h home.Home,
) (
	snap snapshot.Snapshot,
	err error,
) {
	if s.read {
		return s.snapshot, nil
	}
	snap, err = readLegacySnapshot(ctx, h)
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	s.snapshot, s.read = snap, true
	return snap, nil
}

func readLegacySnapshot(
	ctx context.Context,
	h home.Home,
) (
	snap snapshot.Snapshot,
	err error,
) {
	present, err := location.Present(h)
	if err != nil || !present {
		return snapshot.Snapshot{}, err
	}
	return withLegacyDBs(h, func(
		view *gormdb.DB,
		workspaces *gormdb.DB,
	) (
		snapshot.Snapshot,
		error,
	) {
		events := placementlog.NewEvent(
			filepath.Join(h.Events(), chatEventsFile),
			filepath.Join(h.Events(), treeEventsFile),
		)
		read, err := readHome(ctx, NewRecords(view, workspaces), events)
		if err != nil {
			return snapshot.Snapshot{}, err
		}
		return classifier.Classify(read), nil
	})
}

func withLegacyDBs(
	h home.Home,
	read func(
		view *gormdb.DB,
		workspaces *gormdb.DB,
	) (snapshot.Snapshot, error),
) (
	snap snapshot.Snapshot,
	err error,
) {
	view, err := storesqlite.OpenDB(location.ViewPath(h))
	if err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("migration: open %s: %w", location.ViewFile, err)
	}
	defer func() { err = errors.Join(err, location.Close(view)) }()
	if err = os.MkdirAll(h.Store(), location.StoreDirMode); err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("migration: create the store directory: %w", err)
	}
	workspaces, err := storesqlite.OpenDB(filepath.Join(h.Store(), WorkspaceDBFile))
	if err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("migration: open %s: %w", WorkspaceDBFile, err)
	}
	defer func() { err = errors.Join(err, location.Close(workspaces)) }()
	return read(view, workspaces)
}

func readHome(
	ctx context.Context,
	records interface {
		Projects(ctx context.Context) ([]legacy.Project, error)
		Workspaces(ctx context.Context) ([]legacy.Workspace, error)
		Repos(ctx context.Context) ([]legacy.Repository, error)
	},
	events interface {
		Chats(ctx context.Context) (chats []tree.Chat, unread []string, err error)
		Nodes(ctx context.Context) ([]tree.Node, error)
		Folders(ctx context.Context) ([]tree.Folder, error)
	},
) (
	legacyFacts snapshot.Home,
	err error,
) {
	if legacyFacts.Projects, err = records.Projects(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy projects: %w", err)
	}
	if legacyFacts.Workspaces, err = records.Workspaces(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy workspaces: %w", err)
	}
	if legacyFacts.Repos, err = records.Repos(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy repos: %w", err)
	}
	if legacyFacts.Chats, legacyFacts.UnreadChats, err = events.Chats(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy chats: %w", err)
	}
	if legacyFacts.Nodes, err = events.Nodes(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy nodes: %w", err)
	}
	if legacyFacts.Folders, err = events.Folders(ctx); err != nil {
		return snapshot.Home{}, fmt.Errorf("migration: legacy folders: %w", err)
	}
	return legacyFacts, nil
}
