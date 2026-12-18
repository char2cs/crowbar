package rig

import "testing"

func TestHostThreadsListsAndGetsSeededThreads(t *testing.T) {
	r := New(t)
	r.Thread(r.RepoKey())
	threads := hostThreads{host: r.Host}
	listed, err := threads.List(r.RepoKey())
	if err != nil || len(listed) != 1 {
		t.Fatalf("List = %v, %v", listed, err)
	}
	got, err := threads.Get(ThreadID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	RequireEqual(t, got.ID, ThreadID)
	if _, err = threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
}
