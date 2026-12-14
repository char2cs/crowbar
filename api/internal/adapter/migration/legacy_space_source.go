package migration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	gormdb "gorm.io/gorm"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	workspaceDBFile = "workspace.db"
	chatEventsFile  = "agent_chat.db"
	treeEventsFile  = "tree.db"
)

type LegacySpaceSource struct {
	snapshot LegacySnapshot
	read     bool
}

func NewLegacySpaceSource() *LegacySpaceSource {
	return &LegacySpaceSource{}
}

func (s *LegacySpaceSource) Snapshot(
	ctx context.Context,
	h home.Home,
) (
	snapshot LegacySnapshot,
	err error,
) {
	if s.read {
		return s.snapshot, nil
	}
	snapshot, err = readLegacySnapshot(ctx, h)
	if err != nil {
		return LegacySnapshot{}, err
	}
	s.snapshot, s.read = snapshot, true
	return snapshot, nil
}

func readLegacySnapshot(
	ctx context.Context,
	h home.Home,
) (
	snapshot LegacySnapshot,
	err error,
) {
	present, err := legacyStorePresent(h)
	if err != nil || !present {
		return LegacySnapshot{}, err
	}
	return withLegacyDBs(h, func(
		view *gormdb.DB,
		workspaces *gormdb.DB,
	) (
		LegacySnapshot,
		error,
	) {
		events := NewLegacyEventPlacements(
			filepath.Join(h.Events(), chatEventsFile),
			filepath.Join(h.Events(), treeEventsFile),
		)
		return ReadLegacy(ctx, LegacySources{
			Records:    NewLegacyStoreRecords(view, workspaces),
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
	) (LegacySnapshot, error),
) (
	snapshot LegacySnapshot,
	err error,
) {
	view, err := storesqlite.OpenDB(viewDBPath(h))
	if err != nil {
		return LegacySnapshot{}, fmt.Errorf("migration: open %s: %w", viewDBFile, err)
	}
	defer func() { err = errors.Join(err, closeDB(view)) }()
	if err = os.MkdirAll(h.Store(), storeDirMode); err != nil {
		return LegacySnapshot{}, fmt.Errorf("migration: create the store directory: %w", err)
	}
	workspaces, err := storesqlite.OpenDB(filepath.Join(h.Store(), workspaceDBFile))
	if err != nil {
		return LegacySnapshot{}, fmt.Errorf("migration: open %s: %w", workspaceDBFile, err)
	}
	defer func() { err = errors.Join(err, closeDB(workspaces)) }()
	return read(view, workspaces)
}
