package source

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placements"
	snapshotpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	WorkspaceDBFile = "workspace.db"
	chatEventsFile  = "agent_chat.db"
	treeEventsFile  = "tree.db"
)

type Space struct {
	snapshot snapshotpkg.Snapshot
	read     bool
}

func NewSpace() *Space {
	return &Space{}
}

func (s *Space) Snapshot(
	ctx context.Context,
	h home.Home,
) (
	snapshot snapshotpkg.Snapshot,
	err error,
) {
	if s.read {
		return s.snapshot, nil
	}
	snapshot, err = readLegacySnapshot(ctx, h)
	if err != nil {
		return snapshotpkg.Snapshot{}, err
	}
	s.snapshot, s.read = snapshot, true
	return snapshot, nil
}

func readLegacySnapshot(
	ctx context.Context,
	h home.Home,
) (
	snapshot snapshotpkg.Snapshot,
	err error,
) {
	present, err := viewdb.Present(h)
	if err != nil || !present {
		return snapshotpkg.Snapshot{}, err
	}
	return withLegacyDBs(h, func(
		view *gormdb.DB,
		workspaces *gormdb.DB,
	) (
		snapshotpkg.Snapshot,
		error,
	) {
		events := placements.NewEvent(
			filepath.Join(h.Events(), chatEventsFile),
			filepath.Join(h.Events(), treeEventsFile),
		)
		return snapshotpkg.Read(ctx, snapshotpkg.Sources{
			Records:    NewRecords(view, workspaces),
			Placements: events,
			Folders:    events,
		})
	})
}

func withLegacyDBs(
	h home.Home,
	read func(
		view *gormdb.DB,
		workspaces *gormdb.DB,
	) (snapshotpkg.Snapshot, error),
) (
	snapshot snapshotpkg.Snapshot,
	err error,
) {
	view, err := storesqlite.OpenDB(viewdb.Path(h))
	if err != nil {
		return snapshotpkg.Snapshot{}, fmt.Errorf("migration: open %s: %w", viewdb.File, err)
	}
	defer func() { err = errors.Join(err, viewdb.Close(view)) }()
	if err = os.MkdirAll(h.Store(), place.StoreDirMode); err != nil {
		return snapshotpkg.Snapshot{}, fmt.Errorf("migration: create the store directory: %w", err)
	}
	workspaces, err := storesqlite.OpenDB(filepath.Join(h.Store(), WorkspaceDBFile))
	if err != nil {
		return snapshotpkg.Snapshot{}, fmt.Errorf("migration: open %s: %w", WorkspaceDBFile, err)
	}
	defer func() { err = errors.Join(err, viewdb.Close(workspaces)) }()
	return read(view, workspaces)
}
