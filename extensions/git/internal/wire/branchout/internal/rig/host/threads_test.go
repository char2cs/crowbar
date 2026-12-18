package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig/host"
)

func TestHostThreadsGetsAndMovesTheSeededThread(t *testing.T) {
	r := rig.New(t)
	threads := host.Threads{Host: r.Host}
	got, err := threads.Get(rig.ThreadID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	rig.RequireEqual(t, got.LastTurn.ID, rig.TurnID)
	if err = threads.Move(rig.ThreadID, r.RepoKey(), nil, nil); err != nil {
		t.Fatalf("Move: %v", err)
	}
	if _, err = threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
}
