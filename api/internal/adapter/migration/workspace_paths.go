package migration

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	gormdb "gorm.io/gorm"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const retiredTable = "workspace_paths"

func planWorkspacePaths(
	_ context.Context,
	env migrate.Env,
) (
	plan migrate.Plan,
	err error,
) {
	present, err := legacyStorePresent(env.Home)
	if err != nil || !present {
		return migrate.Plan{}, err
	}
	return migrate.Plan{
		Actions: []migrate.Action{{
			Kind: migrate.Convert, Subject: "state/view.db: drop table " + retiredTable, Count: migrate.Unknown,
		}},
		RewritesState: true,
	}, nil
}

func dropWorkspacePaths(
	ctx context.Context,
	env migrate.Env,
	_ *migrate.Checkpoints,
) (
	counts migrate.Counts,
	err error,
) {
	return nil, withViewDB(env.Home, func(db *gormdb.DB) error {
		return dropRetiredTable(ctx, db, retiredTable)
	})
}

func verifyWorkspacePaths(
	ctx context.Context,
	env migrate.Env,
) (
	err error,
) {
	return withViewDB(env.Home, func(db *gormdb.DB) error {
		if db.WithContext(ctx).Migrator().HasTable(retiredTable) {
			return fmt.Errorf("migration: view.db still holds table %s", retiredTable)
		}
		return nil
	})
}

func dropRetiredTable(
	ctx context.Context,
	db *gormdb.DB,
	table string,
) (
	err error,
) {
	if err := db.WithContext(ctx).Migrator().DropTable(table); err != nil {
		return fmt.Errorf("migration: drop table %s: %w", table, err)
	}
	return nil
}

func withViewDB(
	h home.Home,
	fn func(db *gormdb.DB) error,
) (
	err error,
) {
	present, err := legacyStorePresent(h)
	if err != nil || !present {
		return err
	}
	db, err := storesqlite.OpenDB(viewDBPath(h))
	if err != nil {
		return fmt.Errorf("migration: open %s: %w", viewDBFile, err)
	}
	return errors.Join(fn(db), closeDB(db))
}

func viewDBPath(
	h home.Home,
) (
	path string,
) {
	return filepath.Join(h.State(), viewDBFile)
}

func closeDB(
	db *gormdb.DB,
) (
	err error,
) {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("migration: %s handle: %w", viewDBFile, err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("migration: close %s: %w", viewDBFile, err)
	}
	return nil
}
