package source

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/core/home"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Rows struct {
	home home.Home
}

func NewRows(
	h home.Home,
) *Rows {
	return &Rows{home: h}
}

func (l *Rows) Rows(
	ctx context.Context,
	chatID string,
) (
	rows []ledgerrow.Row,
	err error,
) {
	path, err := firstExisting(
		filepath.Join(l.home.Store(), ledgerstore.FileName),
		place.Target(l.home, place.AgentsFile),
	)
	if err != nil || path == "" {
		return nil, err
	}
	db, err := viewdb.OpenExisting(path)
	if err != nil || db == nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, viewdb.CloseExisting(db)) }()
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
