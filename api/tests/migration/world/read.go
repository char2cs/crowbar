package world

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"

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
	legacy := migration.NewLegacySources()
	w.chats, w.operations = legacy.Chats, legacy.Operations
	if w.snapshot, err = legacy.Snapshots.Snapshot(ctx, h); err != nil {
		return World{}, fmt.Errorf("world: read the legacy snapshot: %w", err)
	}
	if w.ledgers, err = readLedgers(ctx, &w, filepath.Join(h.Root(), "state", "store", "chat_ledger.db")); err != nil {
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
		return nil, fmt.Errorf("world: open %s: %w", file, err)
	}
	w.closers = append(w.closers, db.Close)
	found, err := db.QueryContext(ctx,
		"SELECT chat_id, seq, kind, turn_id, scope, at, body FROM chat_ledger ORDER BY chat_id, seq")
	if err != nil {
		return nil, fmt.Errorf("world: query the chat ledger: %w", err)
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
		return ledgerrow.Row{}, fmt.Errorf("world: scan a ledger row: %w", err)
	}
	row.Kind, row.At, row.Body = ledgerrow.Kind(kind), time.UnixMicro(at).UTC(), body
	return row, nil
}
