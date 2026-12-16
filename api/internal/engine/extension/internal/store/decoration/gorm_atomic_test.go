package decoration_test

import (
	"context"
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

type signalLog struct {
	signals []event.Signal
}

func (l *signalLog) Signal(
	sig event.Signal,
) {
	l.signals = append(l.signals, sig)
}

type gormRig struct {
	store *decoration.Store
	log   *signalLog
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
	log := &signalLog{}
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

func TestGormAtomicRejectsForeignTransactions(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	atomic := decoration.NewGormAtomic(gormTransactions{db: db, foreign: true})

	err = atomic.Atomically(context.Background(), func(decoration.Session) error { return nil })

	require.ErrorContains(t, err, "not *gorm.DB")
}
