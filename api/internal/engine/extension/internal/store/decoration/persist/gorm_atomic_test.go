package persist_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persist"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persisted"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/persistport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type revisionTx struct {
	db *gorm.DB
}

func (t revisionTx) FindByKey(
	ctx context.Context,
	space string,
) (
	*persisted.RevisionRecord,
	error,
) {
	var records []persisted.RevisionRecord
	err := t.db.WithContext(ctx).Where("space = ?", space).Limit(1).Find(&records).Error
	if err != nil || len(records) == 0 {
		return nil, err
	}
	return &records[0], nil
}

func (t revisionTx) Save(
	ctx context.Context,
	record persisted.RevisionRecord,
) error {
	return t.db.WithContext(ctx).Save(&record).Error
}

func (t revisionTx) Delete(
	ctx context.Context,
	space string,
) error {
	return t.db.WithContext(ctx).Delete(&persisted.RevisionRecord{}, "space = ?", space).Error
}

func (t revisionTx) Native() any { return t.db }

type foreignTx struct{ revisionTx }

func (t revisionTx) FindAll(
	_ context.Context,
) (
	records []persisted.RevisionRecord,
	err error,
) {
	err = t.db.Find(&records).Error
	return records, err
}

func (foreignTx) Native() any { return "not a gorm handle" }

type gormTransactions struct {
	db      *gorm.DB
	foreign bool
}

func (g gormTransactions) Atomically(
	ctx context.Context,
	fn func(tx store.Tx[persisted.RevisionRecord, string]) error,
) error {
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(g.tx(tx))
	})
}

func (g gormTransactions) tx(
	db *gorm.DB,
) (
	tx store.Tx[persisted.RevisionRecord, string],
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
	store decoration.Store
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
	atomic := decoration.New(persist.NewGormAtomic(gormTransactions{db: db}), log)
	return gormRig{store: atomic, log: log, db: db}
}

func badge(
	owner extension.ID,
	id string,
) subject.Key {
	return keyOf(owner, spaceOne, subject.TargetFolder, id, "row.badges")
}

func fileKey(
	owner extension.ID,
	id string,
) subject.Key {
	return keyOf(owner, spaceOne, subject.TargetFile, id, "row.badges")
}

func (g gormRig) set(
	t *testing.T,
	key subject.Key,
	data string,
) {
	t.Helper()
	require.NoError(t, g.store.Items.Set(context.Background(), key, itemsOf(subject.KindBadge, data)))
}

func (g gormRig) keys(
	t *testing.T,
) (
	keys []subject.Key,
) {
	t.Helper()
	snapshot, err := g.store.Revisions.Snapshot(context.Background(), spaceOne)
	require.NoError(t, err)
	for _, entry := range snapshot.Entries {
		keys = append(keys, entry.Key)
	}
	return keys
}

func TestGormAtomicRejectsForeignTransactions(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	atomic := persist.NewGormAtomic(gormTransactions{db: db, foreign: true})

	err = atomic.Atomically(context.Background(), func(persistport.Session) error { return nil })

	require.ErrorContains(t, err, "not *gorm.DB")
}

func TestEntryRecordKeepsItemsByteForByte(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "plain", data: `{"text":"M"}`},
		{name: "unicode", data: `{"text":"é ✓ 日本"}`},
		{name: "nested", data: `{"a":{"b":[1,2,{"c":null}]}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newGormRig(t)
			key := badge(gitOwner, "f1")
			g.set(t, key, tt.data)

			snapshot, err := g.store.Revisions.Snapshot(context.Background(), spaceOne)

			require.NoError(t, err)
			require.Len(t, snapshot.Entries, 1)
			require.Equal(t, key, snapshot.Entries[0].Key)
			require.JSONEq(t, `[{"kind":"badge","data":`+tt.data+`}]`, string(snapshot.Entries[0].Items))
		})
	}
}

func TestEntryRecordKeysDifferBySurface(t *testing.T) {
	g := newGormRig(t)
	badges := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges")
	subtitle := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.subtitle")
	g.set(t, badges, `{}`)
	require.NoError(t, g.store.Items.Set(context.Background(), subtitle, itemsOf(subject.KindSubtitle, `{}`)))

	require.ElementsMatch(t, []subject.Key{badges, subtitle}, g.keys(t))
}

func TestRevisionRecordCountsAcrossTransactions(t *testing.T) {
	g := newGormRig(t)
	g.set(t, badge(gitOwner, "f1"), `{"n":1}`)
	g.set(t, badge(gitOwner, "f1"), `{"n":2}`)
	g.set(t, badge(gitOwner, "f1"), `{"n":3}`)

	snapshot, err := g.store.Revisions.Snapshot(context.Background(), spaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(3), snapshot.Revision)
}

const (
	spaceOne = "space-1"
	spaceTwo = "space-2"
	gitOwner = extension.ID("git")
	other    = extension.ID("other")
)

func keyOf(
	owner extension.ID,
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

func itemsOf(
	kind subject.Kind,
	data string,
) []stored.Item {
	return []stored.Item{{Kind: kind, Data: json.RawMessage(data)}}
}
