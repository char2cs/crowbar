package entry_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/extension/entry"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	portstorage "github.com/char2cs/crowbar/api/internal/engine/extension/port/storage"
)

var (
	_ portstorage.EntryReader = entry.Store(nil)
	_ portstorage.EntryWriter = entry.Store(nil)
	_ portstorage.BatchWriter = entry.Store(nil)
)

const (
	git  domainextension.ID = "git"
	flow domainextension.ID = "flow"
)

func openDB(
	t *testing.T,
) *gorm.DB {
	t.Helper()
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "extension.db"))
	require.NoError(t, err)
	return db
}

func schemaNames(
	t *testing.T,
	db *gorm.DB,
) (
	names []string,
) {
	t.Helper()
	require.NoError(t, db.Raw("SELECT name FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY name").Scan(&names).Error)
	return names
}

func revision(
	n uint64,
) *uint64 {
	return &n
}

func newEntries(t *testing.T) entry.Store {
	t.Helper()
	entries, err := entry.New(openDB(t))
	require.NoError(t, err)
	return entries
}

func TestEntries_SetIncrementsTheRevisionAndGetReturnsIt(t *testing.T) {
	ctx := context.Background()
	entries := newEntries(t)

	first, err := entries.Set(ctx, git, "k", []byte("a"), nil)
	require.NoError(t, err)
	second, err := entries.Set(ctx, git, "k", []byte("b"), nil)
	require.NoError(t, err)

	tests := []struct {
		name  string
		owner domainextension.ID
		key   string
		want  storage.Entry
		found bool
	}{
		{"latest write", git, "k", storage.Entry{Value: []byte("b"), Revision: 2}, true},
		{"other owner", flow, "k", storage.Entry{}, false},
		{"missing key", git, "x", storage.Entry{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found, err := entries.Get(ctx, tt.owner, tt.key)

			require.NoError(t, err)
			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.want, got)
		})
	}
	assert.Equal(t, []uint64{1, 2}, []uint64{first, second})
}

func TestEntries_SetWithAnIfRevision(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		ifRev    *uint64
		conflict bool
		current  uint64
		stored   []byte
	}{
		{"matching revision", revision(1), false, 0, []byte("b")},
		{"stale revision", revision(7), true, 1, []byte("a")},
		{"must not exist but does", revision(0), true, 1, []byte("a")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := newEntries(t)
			_, err := entries.Set(ctx, git, "k", []byte("a"), nil)
			require.NoError(t, err)

			_, err = entries.Set(ctx, git, "k", []byte("b"), tt.ifRev)

			var conflict storage.Conflict
			assert.Equal(t, tt.conflict, errors.As(err, &conflict))
			assert.Equal(t, tt.current, conflict.Revision)
			got, _, getErr := entries.Get(ctx, git, "k")
			require.NoError(t, getErr)
			assert.Equal(t, tt.stored, got.Value)
		})
	}
}

func TestEntries_SetCreatesWhenIfRevisionIsZeroAndTheKeyIsAbsent(t *testing.T) {
	entries := newEntries(t)

	rev, err := entries.Set(context.Background(), git, "k", []byte("a"), revision(0))

	require.NoError(t, err)
	assert.Equal(t, uint64(1), rev)
}

func TestEntries_Delete(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		key      string
		ifRev    *uint64
		conflict bool
		gone     bool
	}{
		{"unconditional", "k", nil, false, true},
		{"matching revision", "k", revision(1), false, true},
		{"stale revision", "k", revision(5), true, false},
		{"missing key", "none", nil, false, false},
		{"missing key with revision", "none", revision(1), true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := newEntries(t)
			_, err := entries.Set(ctx, git, "k", []byte("a"), nil)
			require.NoError(t, err)

			err = entries.Delete(ctx, git, tt.key, tt.ifRev)

			var conflict storage.Conflict
			assert.Equal(t, tt.conflict, errors.As(err, &conflict))
			_, found, getErr := entries.Get(ctx, git, "k")
			require.NoError(t, getErr)
			assert.Equal(t, !tt.gone, found)
		})
	}
}

func TestEntries_RevisionsStayMonotonicAcrossDeleteAndRecreate(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		ifRev    *uint64
		conflict bool
	}{
		{"revision from before the delete", revision(1), true},
		{"must not exist", revision(0), false},
		{"unconditional", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := newEntries(t)
			first, err := entries.Set(ctx, git, "k", []byte("a"), nil)
			require.NoError(t, err)
			require.NoError(t, entries.Delete(ctx, git, "k", nil))

			rev, err := entries.Set(ctx, git, "k", []byte("b"), tt.ifRev)

			var conflict storage.Conflict
			assert.Equal(t, tt.conflict, errors.As(err, &conflict))
			assert.Equal(t, tt.conflict, rev == 0)
			assert.True(t, tt.conflict || rev > first+1)
		})
	}
}

func TestEntries_ListReturnsTheOwnersKeysUnderAPrefixInOrder(t *testing.T) {
	ctx := context.Background()
	entries := newEntries(t)
	for _, key := range []string{"logs/2", "logs/1", "log_x", "100%"} {
		_, err := entries.Set(ctx, git, key, []byte("v"), nil)
		require.NoError(t, err)
	}
	_, err := entries.Set(ctx, flow, "logs/3", []byte("v"), nil)
	require.NoError(t, err)

	tests := []struct {
		name   string
		prefix string
		want   []string
	}{
		{"prefix", "logs/", []string{"logs/1", "logs/2"}},
		{"everything", "", []string{"100%", "log_x", "logs/1", "logs/2"}},
		{"wildcards are literal", "log_", []string{"log_x"}},
		{"no match", "zzz", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keys, err := entries.List(ctx, git, tt.prefix)

			require.NoError(t, err)
			assert.Equal(t, tt.want, keys)
		})
	}
}

func TestEntries_BatchAppliesEveryOpOrNone(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		ops  []storage.Op
		keys []string
		fail bool
	}{
		{
			"all apply",
			[]storage.Op{
				{Kind: storage.Set, Key: "b", Value: []byte("1")},
				{Kind: storage.Delete, Key: "a"},
			},
			[]string{"b"},
			false,
		},
		{
			"a stale revision rolls everything back",
			[]storage.Op{
				{Kind: storage.Set, Key: "b", Value: []byte("1")},
				{Kind: storage.Delete, Key: "a", IfRevision: revision(9)},
			},
			[]string{"a"},
			true,
		},
		{
			"later ops see earlier ones",
			[]storage.Op{
				{Kind: storage.Set, Key: "c", Value: []byte("1")},
				{Kind: storage.Set, Key: "c", Value: []byte("2"), IfRevision: revision(1)},
			},
			[]string{"a", "c"},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries := newEntries(t)
			_, err := entries.Set(ctx, git, "a", []byte("x"), nil)
			require.NoError(t, err)

			err = entries.Batch(ctx, git, tt.ops)

			assert.Equal(t, tt.fail, err != nil)
			keys, listErr := entries.List(ctx, git, "")
			require.NoError(t, listErr)
			assert.Equal(t, tt.keys, keys)
		})
	}
}

func TestNewEntriesKeepsTheStoredSchemaNames(t *testing.T) {
	db := openDB(t)

	_, err := entry.New(db)

	require.NoError(t, err)
	require.Equal(t, []string{"extension_entries"}, schemaNames(t, db))
}

func TestSum_AddsOneOwnersValueBytes(t *testing.T) {
	db := openDB(t)
	entries, err := entry.New(db)
	require.NoError(t, err)
	_, err = entries.Set(t.Context(), git, "a", []byte("12345"), nil)
	require.NoError(t, err)
	_, err = entries.Set(t.Context(), flow, "a", []byte("123"), nil)
	require.NoError(t, err)

	got, err := entry.Sum(db)(t.Context(), git)

	require.NoError(t, err)
	assert.Equal(t, uint64(5), got)
}
