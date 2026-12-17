package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func folder(
	id string,
	owner string,
	key string,
) killwrite.Folder {
	return killwrite.Folder{ID: id, Owner: owner, OwnerKey: key}
}

func TestSnapshot_Faults(t *testing.T) {
	busy := folder("busy", "git", "b")
	busy.State.Kind = "busy"
	tests := []struct {
		name string
		snap killwrite.Snapshot
		want error
	}{
		{name: "clean", snap: killwrite.Snapshot{
			Folders: []killwrite.Folder{folder("a", "git", "k")},
			Threads: []killwrite.Placement{{Thread: "t", Folder: "a"}},
		}},
		{name: "duplicated thread", snap: killwrite.Snapshot{
			Threads: []killwrite.Placement{{Thread: "t"}, {Thread: "t"}},
		}, want: killwrite.ErrDuplicate},
		{name: "duplicated folder key", snap: killwrite.Snapshot{
			Folders: []killwrite.Folder{folder("a", "git", "k"), folder("b", "git", "k")},
		}, want: killwrite.ErrDuplicate},
		{name: "duplicated extension", snap: killwrite.Snapshot{
			Extensions: []killwrite.Extension{{ID: "x"}, {ID: "x"}},
		}, want: killwrite.ErrDuplicate},
		{name: "busy folder", snap: killwrite.Snapshot{Folders: []killwrite.Folder{busy}}, want: killwrite.ErrBusy},
		{name: "orphaned thread", snap: killwrite.Snapshot{
			Threads: []killwrite.Placement{{Thread: "t", Folder: "gone"}},
		}, want: killwrite.ErrOrphan},
		{name: "running operation", snap: killwrite.Snapshot{
			Operations: []killwrite.Operation{{ID: "o", Kind: "git.discard", State: "running"}},
		}, want: killwrite.ErrStuck},
		{name: "open create of a pending thread", snap: killwrite.Snapshot{
			Operations: []killwrite.Operation{{ID: "o", Kind: "thread.create", State: "running", Thread: "t"}},
			Records:    []killwrite.Record{{ID: "t"}},
		}, want: killwrite.ErrStuck},
		{name: "finished operation", snap: killwrite.Snapshot{
			Operations: []killwrite.Operation{{ID: "o", State: "succeeded"}},
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.snap.Faults()
			if tc.want == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestSnapshot_OpenIgnoresTheCreateOfAPendingThread(t *testing.T) {
	create := killwrite.Operation{ID: "o", Kind: "thread.create", State: "running", Thread: "t"}
	pending := killwrite.Snapshot{Operations: []killwrite.Operation{create}, Records: []killwrite.Record{{ID: "t"}}}
	started := killwrite.Snapshot{Operations: []killwrite.Operation{create}, Records: []killwrite.Record{{ID: "t", Phase: "running"}}}
	require.False(t, pending.Open())
	require.True(t, started.Open())
}

func TestSnapshot_Lookups(t *testing.T) {
	snap := killwrite.Snapshot{
		Spaces:     []string{"s"},
		Folders:    []killwrite.Folder{folder("a", "git", "k"), {ID: "d", Owner: "git", Detached: true}},
		Threads:    []killwrite.Placement{{Thread: "t", Folder: "a"}},
		Operations: []killwrite.Operation{{State: "accepted"}},
		Extensions: []killwrite.Extension{{ID: "x", Version: "1"}},
	}
	placement, found := snap.Thread("t")
	require.True(t, found)
	require.Equal(t, "a", placement.Folder)
	_, found = snap.Thread("missing")
	require.False(t, found)
	_, found = snap.Folder("a")
	require.True(t, found)
	_, found = snap.Folder("missing")
	require.False(t, found)
	held, found := snap.Extension("x")
	require.True(t, found)
	require.Equal(t, "1", held.Version)
	_, found = snap.Extension("missing")
	require.False(t, found)
	require.True(t, snap.HasSpace("s"))
	require.False(t, snap.HasSpace("other"))
	require.Equal(t, 1, snap.OwnedFolders("git"))
	require.True(t, snap.Open())
}
