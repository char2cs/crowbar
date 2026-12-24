package adapter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	gormdb "gorm.io/gorm"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const privateDirMode os.FileMode = 0o700

type adapter struct {
	home      home.Home
	stores    [ownerCount]*gormdb.DB
	outboxes  [ownerCount]outbox.Outbox
	events    [ownerCount]asynxModels.Store
	snapshots [ownerCount]asynxModels.SnapshotStore
	log       buslog.Log
	ledger    *ledgerstore.Store
	blobs     blob.Store
	closers   []func() error
}

func restrictDirs(
	h home.Home,
) error {
	for _, dir := range []string{h.Root(), h.State(), h.Events(), h.Store()} {
		if err := os.MkdirAll(dir, privateDirMode); err != nil {
			return fmt.Errorf("adapter: create %s: %w", dir, err)
		}
		if dir == h.Root() {
			continue
		}
		if err := os.Chmod(dir, privateDirMode); err != nil {
			return fmt.Errorf("adapter: restrict %s: %w", dir, err)
		}
	}
	return nil
}

func openContainer(
	ctx context.Context,
	h home.Home,
	cfg adapterOpts,
) (
	c *adapter,
	err error,
) {
	o := openSession{store: cfg.storeOptions()}
	defer func() {
		if err != nil {
			err = errors.Join(err, o.unwind())
		}
	}()

	opened := &adapter{home: h}
	for owner := Space; owner < ownerCount; owner++ {
		opened.stores[owner], opened.outboxes[owner] = o.owner(ctx, h.Store(), owner)
		if owner.eventSourced() {
			opened.events[owner] = o.eventStore(h.Store(), owner.file(), owner.name()+" event store")
			opened.snapshots[owner] = o.snapshotStore(h.Store(), owner.file(), owner.name()+" snapshot store")
		}
	}
	opened.log = o.log(opened.stores[Bus], o.viewDB(h.Store(), Bus.file(), "bus log reads"))
	opened.ledger = o.ledger(ctx, filepath.Join(h.Store(), Agents.file()), cfg.clock)
	opened.blobs = o.blobs(h.Content(), opened)
	if o.err != nil {
		return nil, o.err
	}

	opened.closers = slices.Clone(o.rollback)
	return opened, nil
}

func New(
	opts ...Option,
) (
	Container,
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

	opened, err := openContainer(context.Background(), h, cfg)
	if err != nil {
		return nil, err
	}
	return opened, nil
}

func (c *adapter) Store(
	owner Owner,
) (
	db *gormdb.DB,
) {
	return c.stores[owner]
}

func (c *adapter) Outbox(
	owner Owner,
) (
	box outbox.Outbox,
) {
	return c.outboxes[owner]
}

func (c *adapter) EventStore(
	owner Owner,
) (
	store asynxModels.Store,
	ok bool,
) {
	store = c.events[owner]
	return store, store != nil
}

func (c *adapter) SnapshotStore(
	owner Owner,
) (
	store asynxModels.SnapshotStore,
	ok bool,
) {
	store = c.snapshots[owner]
	return store, store != nil
}

func (c *adapter) Log() buslog.Log {
	return c.log
}

func (c *adapter) Blobs() blob.Store {
	return c.blobs
}

func (c *adapter) Home() home.Home {
	return c.home
}

func (c *adapter) Close() error {
	var errs []error
	for i := len(c.closers) - 1; i >= 0; i-- {
		errs = append(errs, c.closers[i]())
	}
	c.closers = nil
	return errors.Join(errs...)
}

func (c *adapter) Ledger() *ledgerstore.Store {
	return c.ledger
}
