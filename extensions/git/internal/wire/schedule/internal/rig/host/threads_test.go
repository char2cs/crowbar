package host_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig/host"
)

func TestHostThreadsListsAndGetsSeededThreads(t *testing.T) {
	r := rig.New(t)
	r.Thread(r.RepoKey())
	threads := host.Threads{Host: r.Host}
	listed, err := threads.List(r.RepoKey())
	if err != nil || len(listed) != 1 {
		t.Fatalf("List = %v, %v", listed, err)
	}
	got, err := threads.Get(rig.ThreadID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	rig.RequireEqual(t, got.ID, rig.ThreadID)
	if _, err = threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
}
