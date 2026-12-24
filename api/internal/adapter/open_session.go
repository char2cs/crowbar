package adapter

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	gormdb "gorm.io/gorm"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	eventsqlite "github.com/char2cs/crowbar/api/internal/adapter/eventstore"
	extensionblob "github.com/char2cs/crowbar/api/internal/adapter/extension/blob"
	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

type openSession struct {
	err      error
	store    []storesqlite.Option
	rollback []func() error
}

func (o *openSession) unwind() error {
	var errs []error
	for i := len(o.rollback) - 1; i >= 0; i-- {
		errs = append(errs, o.rollback[i]())
	}
	return errors.Join(errs...)
}

func (o *openSession) owner(
	ctx context.Context,
	dir string,
	owner Owner,
) (
	db *gormdb.DB,
	box outbox.Outbox,
) {
	db = o.viewDB(dir, owner.file(), owner.name()+" store")
	if o.err != nil {
		return db, nil
	}
	box, err := outbox.New(ctx, db)
	if err != nil {
		o.err = fmt.Errorf("adapter: %s outbox: %w", owner.name(), err)
		return db, nil
	}
	return db, box
}

func (o *openSession) log(
	db *gormdb.DB,
	reads *gormdb.DB,
) (
	bus buslog.Log,
) {
	if o.err != nil {
		return nil
	}
	l, err := buslog.New(db, reads)
	if err != nil {
		o.err = fmt.Errorf("adapter: bus log: %w", err)
		return nil
	}
	return l
}

func (o *openSession) blobs(
	root string,
	opened *adapter,
) (
	store blob.Store,
) {
	if o.err != nil {
		return nil
	}
	store, err := blob.Open(
		root,
		opened.ledger.RefInUse,
		extensionblob.Holds(opened.stores[Extension]),
		IconHolder(opened.stores[Folder]),
	)
	if err != nil {
		o.err = fmt.Errorf("adapter: blob store: %w", err)
		return nil
	}
	return store
}

func IconHolder(
	db *gormdb.DB,
) func(
	context.Context,
	string,
) (
	bool,
	error,
) {
	return func(
		ctx context.Context,
		ref string,
	) (
		bool,
		error,
	) {
		held := db.WithContext(ctx)
		if !held.Migrator().HasTable(blob.IconsTable) {
			return false, nil
		}
		var count int64
		err := held.Table(blob.IconsTable).Where("ref = ?", strings.TrimPrefix(ref, blob.RefPrefix)).Count(&count).Error
		if err != nil {
			return false, fmt.Errorf("adapter: icon holds %s: %w", ref, err)
		}
		return count > 0, nil
	}
}

func (o *openSession) eventStore(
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

func (o *openSession) snapshotStore(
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

func (o *openSession) viewDB(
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
	o *openSession,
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

func (o *openSession) ledger(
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

func (o *openSession) writerDB(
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
