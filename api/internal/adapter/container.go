package adapter

import (
	"context"
	"errors"
	"fmt"
	"time"

	asynxModels "github.com/char2cs/asynx/models"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Container struct {
	*legacyStores

	home      home.Home
	owners    [ownerCount]owned
	events    [ownerCount]asynxModels.Store
	snapshots [ownerCount]asynxModels.SnapshotStore
	log       *buslog.Log
	ledger    *ledgerstore.Store
	blobs     *blob.Store
	closers   []func() error
}

func New(
	opts ...Option,
) (
	*Container,
	error,
) {
	cfg := adapterOpts{clock: time.Now}
	for _, o := range opts {
		o(&cfg)
	}

	h, err := home.ResolveDir(cfg.homeDir)
	if err != nil {
		return nil, fmt.Errorf("adapter: home: %w", err)
	}
	if err := restrictDirs(h); err != nil {
		return nil, err
	}

	return openContainer(context.Background(), h, cfg.clock)
}

func (c *Container) Store(
	owner Owner,
) (
	db *gormdb.DB,
) {
	return c.owners[owner].db
}

func (c *Container) Outbox(
	owner Owner,
) (
	box *outbox.Outbox,
) {
	return c.owners[owner].outbox
}

func (c *Container) EventStore(
	owner Owner,
) (
	store asynxModels.Store,
	ok bool,
) {
	store = c.events[owner]
	return store, store != nil
}

func (c *Container) SnapshotStore(
	owner Owner,
) (
	store asynxModels.SnapshotStore,
	ok bool,
) {
	store = c.snapshots[owner]
	return store, store != nil
}

func (c *Container) Log() *buslog.Log {
	return c.log
}

func (c *Container) Blobs() *blob.Store {
	return c.blobs
}

func (c *Container) Home() home.Home {
	return c.home
}

func (c *Container) Close() error {
	errs := []error{c.close()}
	for i := len(c.closers) - 1; i >= 0; i-- {
		errs = append(errs, c.closers[i]())
	}
	c.closers = nil
	return errors.Join(errs...)
}
