package adapter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

const privateDirMode os.FileMode = 0o700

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
	c *Container,
	err error,
) {
	o := opens{store: cfg.storeOptions()}
	defer func() {
		if err != nil {
			err = errors.Join(err, o.unwind())
		}
	}()

	c = &Container{home: h}
	for owner := Space; owner < ownerCount; owner++ {
		c.owners[owner] = o.owner(ctx, h.Store(), owner)
		if owner.eventSourced() {
			c.events[owner] = o.eventStore(h.Store(), owner.file(), owner.name()+" event store")
			c.snapshots[owner] = o.snapshotStore(h.Store(), owner.file(), owner.name()+" snapshot store")
		}
	}
	c.log = o.log(c.owners[Bus].db)
	c.ledger = o.ledger(ctx, filepath.Join(h.Store(), Agents.file()), cfg.clock)
	c.blobs = o.blobs(h.Content())
	if o.err != nil {
		return nil, o.err
	}

	c.closers = slices.Clone(o.rollback)
	c.legacyStores = openLegacy(&o, h)
	if o.err != nil {
		return nil, o.err
	}
	return c, nil
}
