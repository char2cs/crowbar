package thread_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/gitspace"
)

type ownedCase struct {
	name   string
	folder string
	want   string
}

func (tc ownedCase) run(r *gitspace.Rig) func(t *testing.T) {
	return func(t *testing.T) {
		r.SeedThread(tc.folder)
		got, err := r.Deps().Threads.Get(gitspace.Thread)
		if err != nil || got.ID != gitspace.Thread {
			t.Fatalf("thread = %+v, %v", got, err)
		}
		if got.Owned != tc.want {
			t.Fatalf("owner = %q, want %q", got.Owned, tc.want)
		}
	}
}

func TestThreadViewGetNamesTheNearestOwnedFolder(t *testing.T) {
	r := gitspace.New(t)
	key, _ := r.AddBranch()
	r.Seed("user:1", key, "/u1")
	r.Seed("user:2", "user:1", "/u2")
	r.Seed("user:loop", "user:loop", "/loop")
	r.Seed("user:orphan", "", "/orphan")
	cases := []ownedCase{
		{"owned folder itself", key, key},
		{"user folder under it", "user:1", key},
		{"nested user folder", "user:2", key},
		{"user folders with no owner above", "user:orphan", ""},
		{"parent loop", "user:loop", ""},
		{"no folder", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(r))
	}
}

func TestThreadViewGetReportsFailures(t *testing.T) {
	r := gitspace.New(t)
	if _, err := r.Deps().Threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
	r.SeedThread(r.RepoKey())
	r.Host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if _, err := r.Deps().Threads.Get(gitspace.Thread); err == nil {
		t.Fatal("Get ignored a folder listing failure")
	}
}
