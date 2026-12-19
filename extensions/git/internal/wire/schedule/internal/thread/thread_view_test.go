package thread_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainthread "github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig"
)

func TestThreadViewListReturnsTheIDsInAFolder(t *testing.T) {
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Thread(key)
	ids, err := r.Deps().Threads.List(key)
	if err != nil || !slices.Equal(ids, []string{rig.ThreadID}) {
		t.Fatalf("List = %v, %v", ids, err)
	}
	ids, err = r.Deps().Threads.List("empty")
	if err != nil || len(ids) != 0 {
		t.Fatalf("List of an empty folder = %v, %v", ids, err)
	}
	r.Host.Faults.Inject(fault.CallThreadsList, fault.NewError(fault.KindFailed, "boom"), 1)
	if _, err = r.Deps().Threads.List(key); err == nil {
		t.Fatal("List ignored a host failure")
	}
}

type ownedCase struct {
	name   string
	folder string
	want   string
}

func (tc ownedCase) run(r *rig.Rig) func(t *testing.T) {
	return func(t *testing.T) {
		r.Host.Threads.Seed(domainthread.ThreadInfo{ID: rig.ThreadID, SpaceID: rig.SpaceID}, tc.folder)
		got, err := r.Deps().Threads.Get(rig.ThreadID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		rig.RequireEqual(t, [2]string{got.ID, got.Owned}, [2]string{rig.ThreadID, tc.want})
	}
}

func TestThreadViewGetNamesTheNearestOwnedFolder(t *testing.T) {
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Seed("user:1", key, "/u1", "")
	r.Seed("user:2", "user:1", "/u2", "")
	r.Seed("user:loop", "user:loop", "/loop", "")
	r.Seed("user:orphan", "", "/orphan", "")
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
	r := rig.New(t)
	if _, err := r.Deps().Threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
	r.Thread(r.RepoKey())
	r.Host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if _, err := r.Deps().Threads.Get(rig.ThreadID); err == nil {
		t.Fatal("Get ignored a folder listing failure")
	}
}
