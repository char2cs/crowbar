package adapter

import (
	"context"
	"fmt"
	"time"

	gormdb "gorm.io/gorm"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

func (c *Container) Ledger() *ledgerstore.Store {
	return c.ledger
}

func (o *opens) ledger(
	ctx context.Context,
	path string,
	clock func() time.Time,
) (
	store *ledgerstore.Store,
) {
	db := o.writerDB(path, "ledger db")
	if o.err != nil {
		return nil
	}
	opened, err := ledgerstore.Open(ctx, db, clock)
	if err != nil {
		o.err = fmt.Errorf("adapter: ledger: %w", err)
		return nil
	}
	return opened
}

func (o *opens) writerDB(
	path string,
	what string,
) (
	db *gormdb.DB,
) {
	return openOne(o, what, func() (
		*gormdb.DB,
		error,
	) {
		return storesqlite.OpenDB(path)
	}, closeViewDB)
}
