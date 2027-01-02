package tree_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	benchFolders = 300
	benchThreads = 2000
)

func crowded() tree.Tree {
	repo := folder.Folder{ID: "repo", Space: testSpace, OwnerKey: "repo"}
	folders := []folder.Folder{folder.Restore(repo, folder.ExtensionOwner(gitOwner), "")}
	threads := map[thread.ID]folder.Placement{}
	for at := range benchFolders {
		made := folder.Folder{ID: fmt.Sprintf("wt-%d", at), Space: testSpace, Parent: "repo", OwnerKey: fmt.Sprint(at), Order: at}
		folders = append(folders, folder.Restore(made, folder.ExtensionOwner(gitOwner), thread.ID(fmt.Sprintf("t-%d", at))))
	}
	for at := range benchThreads {
		threads[thread.ID(fmt.Sprintf("t-%d", at))] = folder.Placement{Folder: fmt.Sprintf("wt-%d", at%benchFolders), Order: at}
	}
	return tree.Load(testSpace, folders, threads)
}

func BenchmarkLoad(b *testing.B) {
	stored := crowded()
	folders, threads := stored.Folders(), stored.Placements()
	for b.Loop() {
		tree.Load(testSpace, folders, threads)
	}
}

func BenchmarkMoveFolder(b *testing.B) {
	current := crowded()
	for b.Loop() {
		_, err := current.MoveFolder("wt-7", "wt-9", 0, workingSet{})
		require.NoError(b, err)
	}
}

func BenchmarkMoveThread(b *testing.B) {
	current := crowded()
	for b.Loop() {
		_, err := current.MoveThread("t-1507", folder.Placement{Folder: "wt-9"}, 0, workingSet{})
		require.NoError(b, err)
	}
}
