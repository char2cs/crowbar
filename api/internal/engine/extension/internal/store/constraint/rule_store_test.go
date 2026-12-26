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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

type memoryRecords struct {
	mu    sync.Mutex
	items map[string]constraint.Record
	saves int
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
	m.saves++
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

func lockDeny() constraint.Rule {
	return constraint.Rule{On: constraint.FileWrite, Effect: constraint.Deny, Reason: "Read-only: this branch is locked"}
}

func reparent() constraint.Rule {
	return constraint.Rule{On: constraint.Move, Effect: constraint.Run, Then: "git.reparent"}
}

func TestClear(t *testing.T) {
	tests := []struct {
		name   string
		folder string
		wantF1 []constraint.Rule
		wantF2 []constraint.Rule
	}{
		{name: "drops the folder only", folder: "f1", wantF2: []constraint.Rule{reparent()}},
		{name: "unknown folder changes nothing", folder: "f3", wantF1: []constraint.Rule{lockDeny()}, wantF2: []constraint.Rule{reparent()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())
			ctx := context.Background()
			require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny()}))
			require.NoError(t, store.Set(ctx, "git", "f2", []constraint.Rule{reparent()}))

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
	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny()}))

	require.NoError(t, store.Clear(ctx, "git", "f1"))

	require.False(t, records.has("git"))
}

func TestConstraints(t *testing.T) {
	tests := []struct {
		name      string
		extension string
		folder    string
		want      []constraint.Rule
	}{
		{name: "owner's folder", extension: "git", folder: "f1", want: []constraint.Rule{lockDeny(), reparent()}},
		{name: "other folder", extension: "git", folder: "f2"},
		{name: "other extension", extension: "notes", folder: "f1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())
			ctx := context.Background()
			require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny(), reparent()}))

			got, err := store.Constraints(ctx, tt.extension, tt.folder)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestByFolderReadsEveryFolderOfTheExtensionAlone(t *testing.T) {
	store := constraint.New(newMemoryRecords())
	ctx := context.Background()
	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny()}))
	require.NoError(t, store.Set(ctx, "git", "f2", []constraint.Rule{reparent()}))
	require.NoError(t, store.Set(ctx, "notes", "f3", []constraint.Rule{lockDeny()}))

	got, err := store.ByFolder(ctx, "git")

	require.NoError(t, err)
	require.Equal(t, map[string][]constraint.Rule{"f1": {lockDeny()}, "f2": {reparent()}}, got)
}

func TestSettingWhatIsAlreadyHeldWritesNothing(t *testing.T) {
	records := newMemoryRecords()
	store := constraint.New(records)
	ctx := context.Background()
	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny()}))
	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny()}))
	require.NoError(t, store.Clear(ctx, "git", "f2"))

	require.Equal(t, 1, records.saves)

	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{reparent()}))

	require.Equal(t, 2, records.saves)
}

func TestDropExtension(t *testing.T) {
	records := newMemoryRecords()
	store := constraint.New(records)
	ctx := context.Background()
	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny()}))
	require.NoError(t, store.Set(ctx, "notes", "f9", []constraint.Rule{lockDeny()}))

	require.NoError(t, store.DropExtension(ctx, "git"))

	require.False(t, records.has("git"))
	require.True(t, records.has("notes"))
}

func TestDropFileWrite(t *testing.T) {
	tests := []struct {
		name    string
		covered func(string) bool
		wantF1  []constraint.Rule
		wantF2  []constraint.Rule
	}{
		{name: "nothing covered", covered: func(string) bool { return false }, wantF1: []constraint.Rule{lockDeny(), reparent()}, wantF2: []constraint.Rule{lockDeny()}},
		{name: "covered folder loses file-write only", covered: func(folder string) bool { return folder == "f1" }, wantF1: []constraint.Rule{reparent()}, wantF2: []constraint.Rule{lockDeny()}},
		{name: "everything covered", covered: func(string) bool { return true }, wantF1: []constraint.Rule{reparent()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())
			ctx := context.Background()
			require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny(), reparent()}))
			require.NoError(t, store.Set(ctx, "git", "f2", []constraint.Rule{lockDeny()}))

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
	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny(), reparent()}))
	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{reparent()}))

	got, err := store.Constraints(ctx, "git", "f1")

	require.NoError(t, err)
	require.Equal(t, []constraint.Rule{reparent()}, got)
}

func TestSetEmptyListClears(t *testing.T) {
	records := newMemoryRecords()
	store := constraint.New(records)
	ctx := context.Background()
	require.NoError(t, store.Set(ctx, "git", "f1", []constraint.Rule{lockDeny()}))
	require.NoError(t, store.Set(ctx, "git", "f1", nil))

	require.False(t, records.has("git"))
}

func TestSetLimits(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*testing.T, *memoryRecords)
		folder  string
		rules   []constraint.Rule
		wantErr error
	}{
		{name: "rule too large for an entry", folder: "f1", rules: bulkyRules(), wantErr: fault.ErrInvalid},
		{name: "new folder past the cap", prepare: fillFolders, folder: "extra", rules: []constraint.Rule{lockDeny()}, wantErr: ceiling.ErrFull},
		{name: "known folder at the cap", prepare: fillFolders, folder: "f0", rules: []constraint.Rule{reparent()}},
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
	rules []constraint.Rule,
) error {
	t.Helper()
	records := newMemoryRecords()
	if prepare != nil {
		prepare(t, records)
	}
	return constraint.New(records).Set(context.Background(), "git", folder, rules)
}

func bulkyRules() []constraint.Rule {
	return []constraint.Rule{{On: constraint.FileWrite, Effect: constraint.Deny, Reason: strings.Repeat("x", quota.MaxDecorationBytes)}}
}

func fillFolders(
	t *testing.T,
	records *memoryRecords,
) {
	t.Helper()
	full := map[string][]constraint.Rule{}
	for i := range quota.MaxDecorationsPerKind {
		full["f"+strconv.Itoa(i)] = []constraint.Rule{lockDeny()}
	}
	encoded, err := json.Marshal(full)
	require.NoError(t, err)
	require.NoError(t, records.Save(context.Background(), constraint.Record{Extension: "git", Folders: encoded}))
}

func TestSetValidatesRules(t *testing.T) {
	tests := []struct {
		name    string
		rule    constraint.Rule
		wantErr error
	}{
		{name: "file-write deny", rule: lockDeny()},
		{name: "move deny", rule: constraint.Rule{On: constraint.Move, Effect: constraint.Deny, Reason: "pinned"}},
		{name: "move run", rule: reparent()},
		{name: "unknown op", rule: constraint.Rule{On: "delete", Effect: constraint.Deny, Reason: "r"}, wantErr: fault.ErrInvalid},
		{name: "unknown effect", rule: constraint.Rule{On: constraint.Move, Effect: "warn", Reason: "r"}, wantErr: fault.ErrInvalid},
		{name: "deny without reason", rule: constraint.Rule{On: constraint.Move, Effect: constraint.Deny}, wantErr: fault.ErrInvalid},
		{name: "deny with then", rule: constraint.Rule{On: constraint.Move, Effect: constraint.Deny, Reason: "r", Then: "a"}, wantErr: fault.ErrInvalid},
		{name: "run on file-write", rule: constraint.Rule{On: constraint.FileWrite, Effect: constraint.Run, Then: "a"}, wantErr: fault.ErrInvalid},
		{name: "run without then", rule: constraint.Rule{On: constraint.Move, Effect: constraint.Run}, wantErr: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())

			err := store.Set(context.Background(), "git", "f1", []constraint.Rule{tt.rule})

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestConstraintsRejectCorruptRecord(t *testing.T) {
	records := newMemoryRecords()
	require.NoError(t, records.Save(context.Background(), constraint.Record{Extension: "git", Folders: []byte("{")}))
	store := constraint.New(records)

	_, err := store.Constraints(context.Background(), "git", "f1")

	require.ErrorContains(t, err, "constraint: decode git")
}
