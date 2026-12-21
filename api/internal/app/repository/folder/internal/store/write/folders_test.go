package write_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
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
