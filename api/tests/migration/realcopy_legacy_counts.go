package migration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/database"

	_ "github.com/glebarez/go-sqlite"
)

type RealcopyLegacyCounts struct {
	Workspaces    int
	Threads       int
	ReviewThreads int
}

func CountLegacy(
	ctx context.Context,
	root string,
) (
	counts RealcopyLegacyCounts,
	err error,
) {
	store := filepath.Join(root, "state", "store")
	workspaces := database.Workspaces()
	threads := database.Chats()
	reviews := database.Reviews()
	if counts.Workspaces, err = countTable(ctx, filepath.Join(store, "workspace.db"), workspaces.Name); err != nil {
		return RealcopyLegacyCounts{}, err
	}
	if counts.Threads, err = countTable(ctx, filepath.Join(store, "agent_chat.db"), threads.Name); err != nil {
		return RealcopyLegacyCounts{}, err
	}
	if counts.ReviewThreads, err = countTable(ctx, filepath.Join(store, "review_thread.db"), reviews.Name); err != nil {
		return RealcopyLegacyCounts{}, err
	}
	return counts, nil
}

func countTable(
	ctx context.Context,
	path string,
	table string,
) (
	rows int,
	err error,
) {
	if _, err = os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("realcopy: stat %s: %w", path, err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return 0, fmt.Errorf("realcopy: open %s: %w", path, err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&rows); err != nil {
		return 0, fmt.Errorf("realcopy: count %s in %s: %w", table, path, err)
	}
	return rows, nil
}
