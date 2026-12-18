package constraint_test

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/constrainttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
)

type memoryRecords struct {
	mu    sync.Mutex
	items map[string]constraint.Record
}

func newMemoryRecords() *memoryRecords {
	return &memoryRecords{items: map[string]constraint.Record{}}
}

func (m *memoryRecords) FindByKey(
	_ context.Context,
	id string,
) (
	*constraint.Record,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.items[id]
	if !ok {
		return nil, nil
	}
	return &item, nil
}

func (m *memoryRecords) Save(
	_ context.Context,
	item constraint.Record,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.Extension] = item
	return nil
}

func (m *memoryRecords) Delete(
	_ context.Context,
	id string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, id)
	return nil
}

func (m *memoryRecords) has(
	id string,
) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.items[id]
	return ok
}

func reparent() ruleset.Rule {
	return ruleset.Rule{On: ruleset.Move, Effect: ruleset.Run, Then: "git.reparent"}
}

func TestClear(t *testing.T) {
	tests := []struct {
		name   string
		folder string
		wantF1 []ruleset.Rule
		wantF2 []ruleset.Rule
	}{
		{name: "drops the folder only", folder: "f1", wantF2: []ruleset.Rule{reparent()}},
		{name: "unknown folder changes nothing", folder: "f3", wantF1: []ruleset.Rule{constrainttest.LockDeny()}, wantF2: []ruleset.Rule{reparent()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())
			ctx := context.Background()
			require.NoError(t, store.Set(ctx, "git", "f1", []ruleset.Rule{constrainttest.LockDeny()}))
			require.NoError(t, store.Set(ctx, "git", "f2", []ruleset.Rule{reparent()}))

			require.NoError(t, store.Clear(ctx, "git", tt.folder))

			gotF1, err := store.Constraints(ctx, "git", "f1")
			require.NoError(t, err)
			gotF2, err := store.Constraints(ctx, "git", "f2")
			require.NoError(t, err)
			require.Equal(t, tt.wantF1, gotF1)
			require.Equal(t, tt.wantF2, gotF2)
		})
	}
}

func TestClearLastFolderDeletesRecord(t *testing.T) {
	records := newMemoryRecords()
	store := constraint.New(records)
	ctx := context.Background()
	require.NoError(t, store.Set(ctx, "git", "f1", []ruleset.Rule{constrainttest.LockDeny()}))

	require.NoError(t, store.Clear(ctx, "git", "f1"))

	require.False(t, records.has("git"))
}

func TestConstraints(t *testing.T) {
	tests := []struct {
		name      string
		extension string
		folder    string
		want      []ruleset.Rule
	}{
		{name: "owner's folder", extension: "git", folder: "f1", want: []ruleset.Rule{constrainttest.LockDeny(), reparent()}},
		{name: "other folder", extension: "git", folder: "f2"},
		{name: "other extension", extension: "notes", folder: "f1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())
			ctx := context.Background()
			require.NoError(t, store.Set(ctx, "git", "f1", []ruleset.Rule{constrainttest.LockDeny(), reparent()}))

			got, err := store.Constraints(ctx, tt.extension, tt.folder)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestDropExtension(t *testing.T) {
	records := newMemoryRecords()
	store := constraint.New(records)
	ctx := context.Background()
	require.NoError(t, store.Set(ctx, "git", "f1", []ruleset.Rule{constrainttest.LockDeny()}))
	require.NoError(t, store.Set(ctx, "notes", "f9", []ruleset.Rule{constrainttest.LockDeny()}))

	require.NoError(t, store.DropExtension(ctx, "git"))

	require.False(t, records.has("git"))
	require.True(t, records.has("notes"))
}

func TestDropFileWrite(t *testing.T) {
	tests := []struct {
		name    string
		covered func(string) bool
		wantF1  []ruleset.Rule
		wantF2  []ruleset.Rule
	}{
		{name: "nothing covered", covered: func(string) bool { return false }, wantF1: []ruleset.Rule{constrainttest.LockDeny(), reparent()}, wantF2: []ruleset.Rule{constrainttest.LockDeny()}},
		{name: "covered folder loses file-write only", covered: func(folder string) bool { return folder == "f1" }, wantF1: []ruleset.Rule{reparent()}, wantF2: []ruleset.Rule{constrainttest.LockDeny()}},
		{name: "everything covered", covered: func(string) bool { return true }, wantF1: []ruleset.Rule{reparent()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())
			ctx := context.Background()
			require.NoError(t, store.Set(ctx, "git", "f1", []ruleset.Rule{constrainttest.LockDeny(), reparent()}))
			require.NoError(t, store.Set(ctx, "git", "f2", []ruleset.Rule{constrainttest.LockDeny()}))

			require.NoError(t, store.DropFileWrite(ctx, "git", tt.covered))

			gotF1, err := store.Constraints(ctx, "git", "f1")
			require.NoError(t, err)
			gotF2, err := store.Constraints(ctx, "git", "f2")
			require.NoError(t, err)
			require.Equal(t, tt.wantF1, gotF1)
			require.Equal(t, tt.wantF2, gotF2)
		})
	}
}

func TestSetReplacesFolderList(t *testing.T) {
	store := constraint.New(newMemoryRecords())
	ctx := context.Background()
	require.NoError(t, store.Set(ctx, "git", "f1", []ruleset.Rule{constrainttest.LockDeny(), reparent()}))
	require.NoError(t, store.Set(ctx, "git", "f1", []ruleset.Rule{reparent()}))

	got, err := store.Constraints(ctx, "git", "f1")

	require.NoError(t, err)
	require.Equal(t, []ruleset.Rule{reparent()}, got)
}

func TestSetEmptyListClears(t *testing.T) {
	records := newMemoryRecords()
	store := constraint.New(records)
	ctx := context.Background()
	require.NoError(t, store.Set(ctx, "git", "f1", []ruleset.Rule{constrainttest.LockDeny()}))
	require.NoError(t, store.Set(ctx, "git", "f1", nil))

	require.False(t, records.has("git"))
}

func TestSetLimits(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T, *memoryRecords)
		folder  string
		rules   []ruleset.Rule
		wantErr error
	}{
		{name: "rule too large for an entry", folder: "f1", rules: bulkyRules(), wantErr: fault.ErrInvalid},
		{name: "new folder past the cap", prepare: fillFolders, folder: "extra", rules: []ruleset.Rule{constrainttest.LockDeny()}, wantErr: ceiling.ErrFull},
		{name: "known folder at the cap", prepare: fillFolders, folder: "f0", rules: []ruleset.Rule{reparent()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := setAfter(t, tt.prepare, tt.folder, tt.rules)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func setAfter(
	t *testing.T,
	prepare func(*testing.T, *memoryRecords),
	folder string,
	rules []ruleset.Rule,
) error {
	t.Helper()
	records := newMemoryRecords()
	if prepare != nil {
		prepare(t, records)
	}
	return constraint.New(records).Set(context.Background(), "git", folder, rules)
}

func bulkyRules() []ruleset.Rule {
	return []ruleset.Rule{{On: ruleset.FileWrite, Effect: ruleset.Deny, Reason: strings.Repeat("x", ceiling.MaxDecorationBytes)}}
}

func fillFolders(
	t *testing.T,
	records *memoryRecords,
) {
	t.Helper()
	full := map[string][]ruleset.Rule{}
	for i := range ceiling.MaxDecorationsPerKind {
		full["f"+strconv.Itoa(i)] = []ruleset.Rule{constrainttest.LockDeny()}
	}
	encoded, err := json.Marshal(full)
	require.NoError(t, err)
	require.NoError(t, records.Save(context.Background(), constraint.Record{Extension: "git", Folders: encoded}))
}
