package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func placedFixture(
	t *testing.T,
) spy.Fixture {
	t.Helper()
	f := spy.Open(t)
	tree, err := domaintree.Empty(spy.TestSpace).InsertFolder(spy.UserFolder(t, "holder"), 0)
	require.NoError(t, err)
	tree, err = tree.InsertThread(domainthread.ID("t1"), folder.Placement{Folder: "holder"}, 0)
	require.NoError(t, err)
	placed := ledger.NewAggregate(spy.TestSpace).WithTree(tree)
	require.NoError(t, f.Project(t, ledger.NewAggregate(spy.TestSpace), placed, 1))
	return f
}

func TestStore_SpaceOfFolder(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		want    string
		wantErr error
	}{
		{"a known folder", "holder", spy.TestSpace, nil},
		{"an unknown folder", "ghost", "", store.ErrUnknownFolder},
	}
	f := placedFixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := f.Store.SpaceOfFolder(context.Background(), tc.id)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestStore_SpaceOfThread(t *testing.T) {
	tests := []struct {
		name    string
		thread  domainthread.ID
		want    string
		wantErr error
	}{
		{"a placed thread", "t1", spy.TestSpace, nil},
		{"an unplaced thread", "ghost", "", store.ErrUnknownThread},
	}
	f := placedFixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := f.Store.SpaceOfThread(context.Background(), tc.thread)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
