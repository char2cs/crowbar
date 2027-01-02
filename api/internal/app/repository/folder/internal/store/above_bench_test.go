package store_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	benchFolders = 300
	benchThreads = 2000
)

func BenchmarkStore_Above(b *testing.B) {
	f := Open(b)
	folders := []folder.Folder{}
	threads := map[thread.ID]folder.Placement{}
	for at := range benchFolders {
		folders = append(folders, folder.Restore(UserFolder(b, fmt.Sprintf("wt-%d", at)), folder.UserOwner(), thread.ID(fmt.Sprintf("t-%d", at))))
	}
	for at := range benchThreads {
		threads[thread.ID(fmt.Sprintf("t-%d", at))] = folder.Placement{Folder: fmt.Sprintf("wt-%d", at%benchFolders), Order: at}
	}
	empty := ledger.NewAggregate(TestSpace)
	require.NoError(b, f.Project(b, empty, empty.WithTree(tree.Load(TestSpace, folders, threads)), 1))
	for b.Loop() {
		climbed, err := f.Store.Above(context.Background(), TestSpace, "t-1507")
		require.NoError(b, err)
		require.Len(b, climbed.Folders(), 1)
	}
}
