package write_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/extension/threadflow"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
)

func TestProject_KeepsTheFolderRowsInStepWithTheAggregate(t *testing.T) {
	f := Open(t)
	ctx := context.Background()
	first := UserFolder(t, "first")
	renamed := first
	renamed.Style.Label = "renamed"
	renamed.Rev = 2
	steps := []struct {
		name   string
		after  ledger.Aggregate
		labels []string
	}{
		{"created", AggregateOf(t, first), []string{"first"}},
		{"renamed", AggregateOf(t, renamed), []string{"renamed"}},
		{"deleted", ledger.NewAggregate(TestSpace), nil},
	}
	before := ledger.NewAggregate(TestSpace)

	for version, step := range steps {
		require.NoError(t, f.Project(t, before, step.after, int64(version+1)), step.name)
		snapshot, err := f.Store.Get(ctx, TestSpace)
		require.NoError(t, err)
		var labels []string
		for _, stored := range snapshot.Tree.Folders() {
			labels = append(labels, stored.Style.Label)
		}
		assert.Equal(t, step.labels, labels, step.name)
		before = step.after
	}
}

func TestProject_KeepsOptionsAndTheRemovalMark(t *testing.T) {
	tests := []struct {
		name     string
		options  option.Options
		removing bool
	}{
		{"none", option.Options{}, false},
		{"every one", option.Options{
			NewestFirst: true, Folded: true, Fixed: true, Attention: option.AttentionWaiting,
			Flow: threadflow.Ref{Extension: "flow", ID: "change"},
		}, false},
		{"being removed", option.Options{}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := Open(t)
			stored := UserFolder(t, "row")
			stored.Options = tc.options
			stored.Removing = tc.removing

			require.NoError(t, f.Project(t, ledger.NewAggregate(TestSpace), AggregateOf(t, stored), 1))

			snapshot, err := f.Store.Get(context.Background(), TestSpace)
			require.NoError(t, err)
			kept, _ := snapshot.Tree.Folder("row")
			assert.Equal(t, tc.options, kept.Options)
			assert.Equal(t, tc.removing, kept.Removing)
		})
	}
}

func TestProject_ARowWrittenBeforeOptionsReadsWithoutThem(t *testing.T) {
	f := Open(t)
	for _, column := range []string{"newest_first", "folded", "fixed", "attention", "flow_extension", "flow_id", "removing"} {
		require.NoError(t, f.DB.Exec("ALTER TABLE folders DROP COLUMN "+column).Error)
	}
	require.NoError(t, f.DB.Exec(`INSERT INTO folders (id, space, parent, ord, owner, owner_key, path, icon, title_from,
		font, label, subtext, view, state_kind, state_operation, state_reason, detached, rev, for_thread)
		VALUES ('old', 'space-1', '', 0, 'user', '', '', '', '', '', 'Old', '', '', 'ready', '', '', false, 1, '')`).Error)
	reopened, err := store.New(context.Background(), f.DB)
	require.NoError(t, err)

	snapshot, err := reopened.Get(context.Background(), TestSpace)

	require.NoError(t, err)
	old, found := snapshot.Tree.Folder("old")
	require.True(t, found)
	assert.Equal(t, option.Options{}, old.Options)
	assert.False(t, old.Removing)
}
