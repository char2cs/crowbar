package adapter

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	asynxModels "github.com/char2cs/asynx/models"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	eventsqlite "github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

type opens struct {
	err      error
	store    []storesqlite.Option
	rollback []func() error
}

func (o *opens) unwind() error {
	var errs []error
	for i := len(o.rollback) - 1; i >= 0; i-- {
		errs = append(errs, o.rollback[i]())
	}
	return errors.Join(errs...)
}

func (o *opens) owner(
	ctx context.Context,
	dir string,
	owner Owner,
) (
	db owned,
) {
	db.db = o.viewDB(dir, owner.file(), owner.name()+" store")
	if o.err != nil {
		return db
	}
	box, err := outbox.New(ctx, db.db)
	if err != nil {
		o.err = fmt.Errorf("adapter: %s outbox: %w", owner.name(), err)
		return db
	}
	db.outbox = box
	return db
}

func (o *opens) log(
	db *gormdb.DB,
) (
	bus *buslog.Log,
) {
	if o.err != nil {
		return nil
	}
	l, err := buslog.New(db)
	if err != nil {
		o.err = fmt.Errorf("adapter: bus log: %w", err)
		return nil
	}
	return l
}

func (o *opens) blobs(
	root string,
) (
	store *blob.Store,
) {
	if o.err != nil {
		return nil
	}
	store, err := blob.Open(root)
	if err != nil {
		o.err = fmt.Errorf("adapter: blob store: %w", err)
		return nil
	}
	return store
}

func (o *opens) eventStore(
	dir string,
	name string,
	what string,
) (
	store asynxModels.Store,
) {
	return openOne(o, what, func() (
		asynxModels.Store,
		error,
	) {
		return eventsqlite.NewEventStore(filepath.Join(dir, name), o.store...)
	}, closeEventStore)
}

func (o *opens) snapshotStore(
	dir string,
	name string,
	what string,
) (
	store asynxModels.SnapshotStore,
) {
	return openOne(o, what, func() (
		asynxModels.SnapshotStore,
		error,
	) {
		return eventsqlite.NewSnapshotStore(filepath.Join(dir, name))
	}, closeSnapshotStore)
}

func (o *opens) viewDB(
	dir string,
	name string,
	what string,
) (
	db *gormdb.DB,
) {
	return openOne(o, what, func() (
		*gormdb.DB,
		error,
	) {
		return storesqlite.OpenReadPoolDB(filepath.Join(dir, name), o.store...)
	}, closeViewDB)
}

func openOne[T any](
	o *opens,
	what string,
	open func() (T, error),
	closeFn func(T) error,
) (
	value T,
) {
	var zero T
	if o.err != nil {
		return zero
	}
	v, err := open()
	if err != nil {
		o.err = fmt.Errorf("adapter: %s: %w", what, err)
		return zero
	}
	o.rollback = append(o.rollback, func() error {
		if err := closeFn(v); err != nil {
			return fmt.Errorf("adapter: close %s: %w", what, err)
		}
		return nil
	})
	return v
}

func closeEventStore(
	es asynxModels.Store,
) error {
	if cl, ok := es.(io.Closer); ok {
		return cl.Close()
	}
	return nil
}

func closeSnapshotStore(
	ss asynxModels.SnapshotStore,
) error {
	if cl, ok := ss.(io.Closer); ok {
		return cl.Close()
	}
	return nil
}

func closeViewDB(
	db *gormdb.DB,
) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("adapter: db handle: %w", err)
	}
	return sqlDB.Close()
}
