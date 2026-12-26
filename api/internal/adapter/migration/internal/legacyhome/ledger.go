package legacyhome

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type ledger struct {
	home home.Home
}

func NewRows(
	h home.Home,
) handoffrecord.Ledger {
	return &ledger{home: h}
}

func (l *ledger) Rows(
	ctx context.Context,
	chatID string,
) (
	rows []ledgerrow.Row,
	err error,
) {
	path, err := firstExisting(
		filepath.Join(l.home.Store(), ledgerstore.FileName),
		location.Target(l.home, location.AgentsFile),
	)
	if err != nil || path == "" {
		return nil, err
	}
	db, err := sqlite.OpenExisting(path)
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, location.CloseExisting(db)) }()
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
