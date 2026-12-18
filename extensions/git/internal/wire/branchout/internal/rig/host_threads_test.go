package rig

import "testing"

func TestHostThreadsGetsAndMovesTheSeededThread(t *testing.T) {
	r := New(t)
	threads := hostThreads{host: r.Host}
	got, err := threads.Get(ThreadID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	RequireEqual(t, got.LastTurn.ID, TurnID)
	if err = threads.Move(ThreadID, r.RepoKey(), nil, nil); err != nil {
		t.Fatalf("Move: %v", err)
	}
	if _, err = threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
}
