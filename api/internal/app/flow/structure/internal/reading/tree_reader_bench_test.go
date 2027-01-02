package reading_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/reading"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	benchFolders = 300
	benchThreads = 2000
)

type loadingFolders struct {
	fakeFolders
}

func (f loadingFolders) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	held := f.snapshot.Tree
	return folder.Snapshot{Tree: domaintree.Load(spaceID, held.Folders(), held.Placements())}, nil
}

func crowded() (
	folders []domainfolder.Folder,
	placements map[domainthread.ID]domainfolder.Placement,
	ids []string,
) {
	placements = map[domainthread.ID]domainfolder.Placement{}
	for at := range benchFolders {
		made := ownedFixture(fmt.Sprintf("wt-%d", at), fmt.Sprintf("wt-%d", at/2))
		if at == 0 {
			made.Parent = ""
		}
		folders = append(folders, domainfolder.Restore(made, made.Owner(), domainthread.ID(fmt.Sprintf("t-%d", at))))
	}
	for at := range benchThreads {
		id := fmt.Sprintf("t-%d", at)
		placements[domainthread.ID(id)] = domainfolder.Placement{Folder: fmt.Sprintf("wt-%d", at%benchFolders), Order: at}
		ids = append(ids, id)
	}
	return folders, placements, ids
}

func BenchmarkTreeReader_Tree(b *testing.B) {
	folders, placements, ids := crowded()
	w := newWorld(folders, placements, ids...)
	reader := reading.New(loadingFolders{w.folders}, w.threads, w.extensions, w.extensions, w.operations)
	for b.Loop() {
		snapshot, err := reader.Tree(context.Background(), spaceID)
		require.NoError(b, err)
		require.Len(b, snapshot.Threads, benchThreads)
	}
}
