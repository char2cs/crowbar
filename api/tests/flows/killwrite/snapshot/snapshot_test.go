package snapshot_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"

	"github.com/stretchr/testify/require"
)

func folder(
	id string,
	key string,
) snapshot.Folder {
	return snapshot.Folder{ID: id, Owner: "git", OwnerKey: key}
}

func TestSnapshot_Faults(t *testing.T) {
	busy := folder("busy", "b")
	busy.State.Kind = "busy"
	tests := []struct {
		name string
		snap snapshot.Snapshot
		want error
	}{
		{name: "clean", snap: snapshot.Snapshot{
			Folders: []snapshot.Folder{folder("a", "k")},
			Threads: []snapshot.Placement{{Thread: "t", Folder: "a"}},
		}},
		{name: "duplicated thread", snap: snapshot.Snapshot{
			Threads: []snapshot.Placement{{Thread: "t"}, {Thread: "t"}},
		}, want: snapshot.ErrDuplicate},
		{name: "duplicated folder key", snap: snapshot.Snapshot{
			Folders: []snapshot.Folder{folder("a", "k"), folder("b", "k")},
		}, want: snapshot.ErrDuplicate},
		{name: "duplicated extension", snap: snapshot.Snapshot{
			Extensions: []snapshot.Extension{{ID: "x"}, {ID: "x"}},
		}, want: snapshot.ErrDuplicate},
		{name: "busy folder", snap: snapshot.Snapshot{Folders: []snapshot.Folder{busy}}, want: snapshot.ErrBusy},
		{name: "orphaned thread", snap: snapshot.Snapshot{
			Threads: []snapshot.Placement{{Thread: "t", Folder: "gone"}},
		}, want: snapshot.ErrOrphan},
		{name: "running operation", snap: snapshot.Snapshot{
			Operations: []snapshot.Operation{{ID: "o", Kind: "git.discard", State: "running"}},
		}, want: snapshot.ErrStuck},
		{name: "open create of a pending thread", snap: snapshot.Snapshot{
			Operations: []snapshot.Operation{{ID: "o", Kind: "thread.create", State: "running", Thread: "t"}},
			Records:    []snapshot.Record{{ID: "t"}},
		}, want: snapshot.ErrStuck},
		{name: "finished operation", snap: snapshot.Snapshot{
			Operations: []snapshot.Operation{{ID: "o", State: "succeeded"}},
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.snap.Faults(), tc.want)
		})
	}
}

func TestSnapshot_OpenIgnoresTheCreateOfAPendingThread(t *testing.T) {
	create := snapshot.Operation{ID: "o", Kind: "thread.create", State: "running", Thread: "t"}
	pending := snapshot.Snapshot{Operations: []snapshot.Operation{create}, Records: []snapshot.Record{{ID: "t"}}}
	started := snapshot.Snapshot{Operations: []snapshot.Operation{create}, Records: []snapshot.Record{{ID: "t", Phase: "running"}}}
	require.False(t, pending.Open())
	require.True(t, started.Open())
}

func TestSnapshot_Lookups(t *testing.T) {
	snap := snapshot.Snapshot{
		Spaces:     []string{"s"},
		Folders:    []snapshot.Folder{folder("a", "k"), {ID: "d", Owner: "git", Detached: true}},
		Threads:    []snapshot.Placement{{Thread: "t", Folder: "a"}},
		Operations: []snapshot.Operation{{State: "accepted"}},
		Extensions: []snapshot.Extension{{ID: "x", Version: "1"}},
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

func TestSnapshot_OpenWaitsForAPendingMove(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "a settled thread", body: `[{"id":"t","phase":"running"}]`},
		{name: "a thread with a move to apply", body: `[{"id":"t","phase":"running","pendingMove":{"to":"f"}}]`, want: true},
		{name: "a new thread with one", body: `[{"id":"t","pendingMove":{"to":"f"}}]`, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var snap snapshot.Snapshot
			require.NoError(t, json.Unmarshal([]byte(tc.body), &snap.Records))

			require.Equal(t, tc.want, snap.Open())
		})
	}
}
