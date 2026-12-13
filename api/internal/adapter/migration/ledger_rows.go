package migration

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type LedgerRows struct {
	home home.Home
}

func NewLedgerRows(
	h home.Home,
) *LedgerRows {
	return &LedgerRows{home: h}
}

func (l *LedgerRows) Rows(
	ctx context.Context,
	chatID string,
) (
	rows []ledger.Row,
	err error,
) {
	path, err := firstExisting(
		filepath.Join(l.home.Store(), ledgerstore.FileName),
		targetPath(l.home, agentsFile),
	)
	if err != nil || path == "" {
		return nil, err
	}
	db, err := openExistingDB(path)
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, closeExistingDB(db)) }()
	store, err := ledgerstore.Open(ctx, db, time.Now)
	if err != nil {
		return nil, fmt.Errorf("migration: open the ledger %s: %w", path, err)
	}
	rows, err = store.Read(ctx, chatID, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("migration: read the ledger of %s: %w", chatID, err)
	}
	return rows, nil
}
