package schedule_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
)

func TestThreadViewListReturnsTheIDsInAFolder(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.thread(key)
	ids, err := r.deps().Threads.List(key)
	if err != nil || !slices.Equal(ids, []string{threadID}) {
		t.Fatalf("List = %v, %v", ids, err)
	}
	ids, err = r.deps().Threads.List("empty")
	if err != nil || len(ids) != 0 {
		t.Fatalf("List of an empty folder = %v, %v", ids, err)
	}
	r.host.Faults.Inject(fault.CallThreadsList, fault.NewError(fault.KindFailed, "boom"), 1)
	if _, err = r.deps().Threads.List(key); err == nil {
		t.Fatal("List ignored a host failure")
	}
}

type ownedCase struct {
	name   string
	folder string
	want   string
}

func (tc ownedCase) run(r *rig) func(t *testing.T) {
	return func(t *testing.T) {
		r.host.Threads.Seed(thread.ThreadInfo{ID: threadID, SpaceID: spaceID}, tc.folder)
		got, err := r.deps().Threads.Get(threadID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		requireEqual(t, [2]string{got.ID, got.Owned}, [2]string{threadID, tc.want})
	}
}

func TestThreadViewGetNamesTheNearestOwnedFolder(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.seed("user:1", key, "/u1", "")
	r.seed("user:2", "user:1", "/u2", "")
	r.seed("user:loop", "user:loop", "/loop", "")
	r.seed("user:orphan", "", "/orphan", "")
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
	r := newRig(t)
	if _, err := r.deps().Threads.Get("none"); err == nil {
		t.Fatal("Get of a missing thread succeeded")
	}
	r.thread(r.repoKey())
	r.host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if _, err := r.deps().Threads.Get(threadID); err == nil {
		t.Fatal("Get ignored a folder listing failure")
	}
}
