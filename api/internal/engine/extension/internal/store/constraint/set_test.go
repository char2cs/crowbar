package constraint_test

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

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
