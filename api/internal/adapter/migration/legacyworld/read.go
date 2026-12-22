package legacyworld

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placements"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/source"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func Read(
	ctx context.Context,
	h home.Home,
) (
	w World,
	err error,
) {
	state := filepath.Join(h.Root(), "state")
	view, err := openGorm(&w, filepath.Join(state, "view.db"))
	if err != nil {
		return World{}, err
	}
	workspaces, err := openGorm(&w, filepath.Join(state, "store", "workspace.db"))
	if err != nil {
		return World{}, errors.Join(err, w.Close())
	}
	events := filepath.Join(state, "events")
	w.trees = placements.NewEvent(filepath.Join(events, "agent_chat.db"), filepath.Join(events, "tree.db"))
	w.records = source.NewRecords(view, workspaces)
	w.FolderChats, w.Drop = source.NewFolderChats(), source.NewDrop()
	if w.snapshot, err = snapshot.Read(ctx, snapshot.Sources{Records: w.records, Placements: w.trees, Folders: w.trees}); err != nil {
		return World{}, errors.Join(fmt.Errorf("legacyworld: read the legacy snapshot: %w", err), w.Close())
	}
	if w.ledgers, err = readLedgers(ctx, &w, filepath.Join(state, "store", "chat_ledger.db")); err != nil {
		return World{}, errors.Join(err, w.Close())
	}
	return w, nil
}

func (w World) Close() error {
	var err error
	for _, closer := range w.closers {
		err = errors.Join(err, closer())
	}
	return err
}

func openGorm(
	w *World,
	file string,
) (
	db *gorm.DB,
	err error,
) {
	db, err = storesqlite.OpenDB(file)
	if err != nil {
		return nil, fmt.Errorf("legacyworld: open %s: %w", file, err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("legacyworld: handle %s: %w", file, err)
	}
	w.closers = append(w.closers, sqlDB.Close)
	return db, nil
}

func readLedgers(
	ctx context.Context,
	w *World,
	file string,
) (
	rows map[string][]ledgerrow.Row,
	err error,
) {
	db, err := sql.Open("sqlite", file)
	if err != nil {
		return nil, fmt.Errorf("legacyworld: open %s: %w", file, err)
	}
	w.closers = append(w.closers, db.Close)
	found, err := db.QueryContext(ctx,
		"SELECT chat_id, seq, kind, turn_id, scope, at, body FROM chat_ledger ORDER BY chat_id, seq")
	if err != nil {
		return nil, fmt.Errorf("legacyworld: query the chat ledger: %w", err)
	}
	defer func() { err = errors.Join(err, found.Close()) }()
	rows = map[string][]ledgerrow.Row{}
	for found.Next() {
		row, scanErr := scanLedger(found)
		if scanErr != nil {
			return nil, scanErr
		}
		rows[row.ChatID] = append(rows[row.ChatID], row)
	}
	return rows, found.Err()
}

func scanLedger(
	found *sql.Rows,
) (
	row ledgerrow.Row,
	err error,
) {
	var kind string
	var at int64
	var body []byte
	if err = found.Scan(&row.ChatID, &row.Seq, &kind, &row.TurnID, &row.Scope, &at, &body); err != nil {
		return ledgerrow.Row{}, fmt.Errorf("legacyworld: scan a ledger row: %w", err)
	}
	row.Kind, row.At, row.Body = ledgerrow.Kind(kind), time.UnixMicro(at).UTC(), body
	return row, nil
}
