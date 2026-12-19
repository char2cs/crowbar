package store_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func placedFixture(
	t *testing.T,
) fixture {
	t.Helper()
	f := open(t)
	tree, err := tree.Empty(testSpace).InsertFolder(userFolder(t, "holder"), 0)
	require.NoError(t, err)
	tree, err = tree.InsertThread(thread.ID("t1"), folder.Placement{Folder: "holder"}, 0)
	require.NoError(t, err)
	placed := store.NewAggregate(testSpace).WithTree(tree)
	require.NoError(t, f.project(t, store.NewAggregate(testSpace), placed, 1))
	return f
}

func TestStore_SpaceOfFolder(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		want    string
		wantErr error
	}{
		{"a known folder", "holder", testSpace, nil},
		{"an unknown folder", "ghost", "", store.ErrUnknownFolder},
	}
	f := placedFixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := f.store.SpaceOfFolder(context.Background(), tc.id)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestStore_SpaceOfThread(t *testing.T) {
	tests := []struct {
		name    string
		thread  thread.ID
		want    string
		wantErr error
	}{
		{"a placed thread", "t1", testSpace, nil},
		{"an unplaced thread", "ghost", "", store.ErrUnknownThread},
	}
	f := placedFixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := f.store.SpaceOfThread(context.Background(), tc.thread)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
