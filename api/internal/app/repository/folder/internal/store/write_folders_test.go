package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

func TestProject_KeepsTheFolderRowsInStepWithTheAggregate(t *testing.T) {
	f := open(t)
	ctx := context.Background()
	first := userFolder(t, "first")
	renamed := first
	renamed.Style.Label = "renamed"
	renamed.Rev = 2
	steps := []struct {
		name   string
		after  store.Aggregate
		labels []string
	}{
		{"created", aggregateOf(t, first), []string{"first"}},
		{"renamed", aggregateOf(t, renamed), []string{"renamed"}},
		{"deleted", store.NewAggregate(testSpace), nil},
	}
	before := store.NewAggregate(testSpace)

	for version, step := range steps {
		require.NoError(t, f.project(t, before, step.after, int64(version+1)), step.name)
		snapshot, err := f.store.Get(ctx, testSpace)
		require.NoError(t, err)
		var labels []string
		for _, stored := range snapshot.Tree.Folders() {
			labels = append(labels, stored.Style.Label)
		}
		assert.Equal(t, step.labels, labels, step.name)
		before = step.after
	}
}
