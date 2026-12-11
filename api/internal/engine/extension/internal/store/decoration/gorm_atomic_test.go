package decoration_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

var _ decoration.Atomic = (*decoration.GormAtomic)(nil)

type revisionTx struct {
	db *gorm.DB
}

func (t revisionTx) FindByKey(
	ctx context.Context,
	space string,
) (
	*decoration.RevisionRecord,
	error,
) {
	var records []decoration.RevisionRecord
	err := t.db.WithContext(ctx).Where("space = ?", space).Limit(1).Find(&records).Error
	if err != nil || len(records) == 0 {
		return nil, err
	}
	return &records[0], nil
}

func (t revisionTx) Save(
	ctx context.Context,
	record decoration.RevisionRecord,
) error {
	return t.db.WithContext(ctx).Save(&record).Error
}

func (t revisionTx) Delete(
	ctx context.Context,
	space string,
) error {
	return t.db.WithContext(ctx).Delete(&decoration.RevisionRecord{}, "space = ?", space).Error
}

func (t revisionTx) Native() any { return t.db }

type foreignTx struct{ revisionTx }

func (t revisionTx) FindAll(
	_ context.Context,
) (
	[]decoration.RevisionRecord,
	error,
) {
	var records []decoration.RevisionRecord
	err := t.db.Find(&records).Error
	return records, err
}

func (foreignTx) Native() any { return "not a gorm handle" }

type gormTransactions struct {
	db      *gorm.DB
	foreign bool
}

func (g gormTransactions) Atomically(
	ctx context.Context,
	fn func(tx port.StoreTx[decoration.RevisionRecord, string]) error,
) error {
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(g.tx(tx))
	})
}

func (g gormTransactions) tx(
	db *gorm.DB,
) (
	tx port.StoreTx[decoration.RevisionRecord, string],
) {
	if g.foreign {
		return foreignTx{revisionTx{db: db}}
	}
	return revisionTx{db: db}
}

type factLog struct {
	facts []event.Fact
	err   error
}

func (l *factLog) Emit(
	_ context.Context,
	tx any,
	fact event.Fact,
) error {
	if _, ok := tx.(*gorm.DB); !ok {
		return fmt.Errorf("emit: transaction is %T", tx)
	}
	if l.err != nil {
		return l.err
	}
	l.facts = append(l.facts, fact)
	return nil
}

type gormRig struct {
	store *decoration.Store
	log   *factLog
	db    *gorm.DB
}

func newGormRig(
	t *testing.T,
) (
	rig gormRig,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	require.NoError(t, decoration.Migrate(db))
	log := &factLog{}
	store := decoration.New(decoration.NewGormAtomic(gormTransactions{db: db}), log)
	return gormRig{store: store, log: log, db: db}
}

func badge(
	owner domain.ExtensionID,
	id string,
) decoration.Key {
	return keyOf(owner, spaceOne, decoration.TargetFolder, id, "row.badges")
}

func fileKey(
	owner domain.ExtensionID,
	id string,
) decoration.Key {
	return keyOf(owner, spaceOne, decoration.TargetFile, id, "row.badges")
}

func (g gormRig) set(
	t *testing.T,
	key decoration.Key,
	data string,
) {
	t.Helper()
	require.NoError(t, g.store.Set(context.Background(), key, itemsOf(decoration.KindBadge, data)))
}

func (g gormRig) keys(
	t *testing.T,
) (
	keys []decoration.Key,
) {
	t.Helper()
	snapshot, err := g.store.Snapshot(context.Background(), spaceOne)
	require.NoError(t, err)
	for _, entry := range snapshot.Entries {
		keys = append(keys, entry.Key)
	}
	return keys
}

func TestGormRollsBackWhenEmitFails(t *testing.T) {
	g := newGormRig(t)
	g.log.err = errEmit

	err := g.store.Set(context.Background(), badge(gitOwner, "f1"), itemsOf(decoration.KindBadge, `{}`))
	snapshot, snapshotErr := g.store.Snapshot(context.Background(), spaceOne)

	require.ErrorIs(t, err, errEmit)
	require.NoError(t, snapshotErr)
	require.Empty(t, snapshot.Entries)
	require.Zero(t, snapshot.Revision)
}

func TestGormAtomicRejectsForeignTransactions(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	atomic := decoration.NewGormAtomic(gormTransactions{db: db, foreign: true})

	err = atomic.Atomically(context.Background(), func(decoration.Session) error { return nil })

	require.ErrorContains(t, err, "not *gorm.DB")
}
