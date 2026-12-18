package world

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFakeSpace_DropFoldersTakesTheirThreadsAndRecords(t *testing.T) {
	held := &FakeSpace{
		Folders: []FakeFolder{{ID: "a"}, {ID: "b"}},
		Threads: []FakeThread{{Thread: "t1", Folder: "a"}, {Thread: "t2", Folder: "b"}},
		Records: []FakeRecord{{ID: "t1"}, {ID: "t2"}},
	}

	held.DropFolders(func(candidate FakeFolder) bool { return candidate.ID == "a" })

	require.Equal(t, []FakeFolder{{ID: "b"}}, held.Folders)
	require.Equal(t, []FakeThread{{Thread: "t2", Folder: "b"}}, held.Threads)
	require.Equal(t, []FakeRecord{{ID: "t2"}}, held.Records)
}
