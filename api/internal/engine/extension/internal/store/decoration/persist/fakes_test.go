package persist_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const GitOwner = domain.ExtensionID("git")

func ItemsOf(
	kind facet.Kind,
	data string,
) []facet.Item {
	return []facet.Item{{Kind: kind, Data: json.RawMessage(data)}}
}

func KeyOf(
	owner domain.ExtensionID,
	space string,
	kind subject.TargetKind,
	id string,
	surface string,
) subject.Key {
	return subject.Key{
		Owner:   owner,
		Space:   space,
		Target:  subject.Target{Kind: kind, ID: id},
		Surface: surface,
	}
}

const Other = domain.ExtensionID("other")

const SpaceOne = "space-1"

const SpaceTwo = "space-2"

func Badge(
	owner domain.ExtensionID,
	id string,
) subject.Key {
	return KeyOf(owner, SpaceOne, subject.TargetFolder, id, "row.badges")
}

type foreignTx struct{ revisionTx }

func (foreignTx) Native() any { return "not a gorm handle" }

type gormRig struct {
	Store decoration.Store
	Log   *signalLog
	Db    *gorm.DB
}

func (g gormRig) Set(
	t *testing.T,
	key subject.Key,
	data string,
) {
	t.Helper()
	require.NoError(t, g.Store.Set(context.Background(), key, ItemsOf(facet.KindBadge, data)))
}

func (g gormRig) Keys(
	t *testing.T,
) (
	keys []subject.Key,
) {
	t.Helper()
	snapshot, err := g.Store.Snapshot(context.Background(), SpaceOne)
	require.NoError(t, err)
	for _, entry := range snapshot.Entries {
		keys = append(keys, entry.Key)
	}
	return keys
}

func NewGormTransactions(
	db *gorm.DB,
) gormTransactions {
	return gormTransactions{Db: db}
}

func NewForeignTransactions(
	db *gorm.DB,
) gormTransactions {
	return gormTransactions{Db: db, Foreign: true}
}

type gormTransactions struct {
	Db      *gorm.DB
	Foreign bool
}

func (g gormTransactions) Atomically(
	ctx context.Context,
	fn func(tx port.StoreTx[persisted.RevisionRecord, string]) error,
) error {
	return g.Db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(g.Tx(tx))
	})
}

func (g gormTransactions) Tx(
	db *gorm.DB,
) (
	tx port.StoreTx[persisted.RevisionRecord, string],
) {
	if g.Foreign {
		return foreignTx{revisionTx{Db: db}}
	}
	return revisionTx{Db: db}
}

func NewGormRig(
	t *testing.T,
) (
	rig gormRig,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	require.NoError(t, persisted.Migrate(db))
	log := &signalLog{}
	store := decoration.New(persist.NewGormAtomic(NewGormTransactions(db)), log)
	return gormRig{Store: store, Log: log, Db: db}
}

type revisionTx struct {
	Db *gorm.DB
}

func (t revisionTx) FindByKey(
	ctx context.Context,
	space string,
) (
	*persisted.RevisionRecord,
	error,
) {
	var records []persisted.RevisionRecord
	err := t.Db.WithContext(ctx).Where("space = ?", space).Limit(1).Find(&records).Error
	if err != nil || len(records) == 0 {
		return nil, err
	}
	return &records[0], nil
}

func (t revisionTx) Save(
	ctx context.Context,
	record persisted.RevisionRecord,
) error {
	return t.Db.WithContext(ctx).Save(&record).Error
}

func (t revisionTx) Delete(
	ctx context.Context,
	space string,
) error {
	return t.Db.WithContext(ctx).Delete(&persisted.RevisionRecord{}, "space = ?", space).Error
}

func (t revisionTx) Native() any { return t.Db }

func (t revisionTx) FindAll(
	_ context.Context,
) (
	records []persisted.RevisionRecord,
	err error,
) {
	err = t.Db.Find(&records).Error
	return records, err
}

type signalLog struct {
	Signals []event.Signal
}

func (l *signalLog) Signal(
	sig event.Signal,
) {
	l.Signals = append(l.Signals, sig)
}
