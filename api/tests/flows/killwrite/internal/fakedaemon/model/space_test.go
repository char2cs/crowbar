package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
)

func TestSpace_DropFoldersTakesTheirThreadsAndRecords(t *testing.T) {
	held := &model.Space{
		Folders: []model.Folder{{ID: "a"}, {ID: "b"}},
		Threads: []model.Thread{{Thread: "t1", Folder: "a"}, {Thread: "t2", Folder: "b"}},
		Records: []model.Record{{ID: "t1"}, {ID: "t2"}},
	}

	held.DropFolders(func(candidate model.Folder) bool { return candidate.ID == "a" })

	require.Equal(t, []model.Folder{{ID: "b"}}, held.Folders)
	require.Equal(t, []model.Thread{{Thread: "t2", Folder: "b"}}, held.Threads)
	require.Equal(t, []model.Record{{ID: "t2"}}, held.Records)
}

func TestSpace_DropRecordRemovesOneRecord(t *testing.T) {
	held := &model.Space{Records: []model.Record{{ID: "a"}, {ID: "b"}}}

	held.DropRecord("a")

	require.Equal(t, []model.Record{{ID: "b"}}, held.Records)
}

func TestSpace_DetachMarksOnlyTheOwnersFolders(t *testing.T) {
	held := &model.Space{Folders: []model.Folder{{ID: "a", Owner: "ext"}, {ID: "b", Owner: "other"}}}

	held.Detach("ext")

	require.True(t, held.Folders[0].Detached)
	require.False(t, held.Folders[1].Detached)
}
