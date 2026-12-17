package fakedaemon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFakeSpace_DropFoldersTakesTheirThreadsAndRecords(t *testing.T) {
	held := &fakeSpace{
		Folders: []fakeFolder{{ID: "a"}, {ID: "b"}},
		Threads: []fakeThread{{Thread: "t1", Folder: "a"}, {Thread: "t2", Folder: "b"}},
		Records: []fakeRecord{{ID: "t1"}, {ID: "t2"}},
	}

	held.dropFolders(func(candidate fakeFolder) bool { return candidate.ID == "a" })

	require.Equal(t, []fakeFolder{{ID: "b"}}, held.Folders)
	require.Equal(t, []fakeThread{{Thread: "t2", Folder: "b"}}, held.Threads)
	require.Equal(t, []fakeRecord{{ID: "t2"}}, held.Records)
}
