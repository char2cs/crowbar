package storage_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/fixture/kvfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestLockStoreGet(t *testing.T) {
	cases := []struct {
		name      string
		key       string
		wantFound bool
		wantValue string
		wantRev   uint64
	}{
		{"present", "locks/a", true, "one", 1},
		{"missing", "locks/missing", false, "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			locks := storage.NewLockStore(kvfix.TableOf(fake.NewStorage(fake.NewFaults())))
			kvfix.RequireNoError(t, locks.Set("locks/a", []byte("one"), 0))
			entry, found, err := locks.Get(tc.key)
			kvfix.RequireNoError(t, err)
			kvfix.RequireEqual(t, found, tc.wantFound)
			kvfix.RequireEqual(t, string(entry.Value), tc.wantValue)
			kvfix.RequireEqual(t, entry.Revision, tc.wantRev)
		})
	}
}

func lockConflictOf(err error) (
	revision uint64,
	conflicted bool,
) {
	var conflict veto.ConflictError
	conflicted = errors.As(err, &conflict)
	return conflict.Revision, conflicted
}

func TestLockStoreSetGuardsByRevision(t *testing.T) {
	cases := []struct {
		name         string
		seed         []string
		Revision     uint64
		wantConflict bool
		wantRevision uint64
	}{
		{"create at revision zero", nil, 0, false, 0},
		{"stale revision zero on existing key", []string{"locks/a"}, 0, true, 1},
		{"matching revision", []string{"locks/a"}, 1, false, 0},
		{"stale revision", []string{"locks/a", "locks/a"}, 1, true, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			locks := storage.NewLockStore(kvfix.TableOf(kvfix.Seeded(t, tc.seed...)))
			err := locks.Set("locks/a", []byte("two"), tc.Revision)
			revision, conflicted := lockConflictOf(err)
			kvfix.RequireEqual(t, conflicted, tc.wantConflict)
			kvfix.RequireEqual(t, revision, tc.wantRevision)
			kvfix.RequireEqual(t, err == nil, !tc.wantConflict)
		})
	}
}

func TestLockStorePropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		call fake.CallName
		kind fake.ErrorKind
		want problem.ErrorKind
		run  func(storage.LockStore) error
	}{
		{"get unavailable", fake.CallStorageGet, fake.KindUnavailable, problem.KindUnavailable, func(l storage.LockStore) error {
			_, _, err := l.Get("locks/a")
			return err
		}},
		{"set full", fake.CallStorageSet, fake.KindFull, problem.KindFull, func(l storage.LockStore) error {
			return l.Set("locks/a", nil, 0)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fake.NewFaults()
			faults.Inject(tc.call, fake.NewError(tc.kind, "fault"), 1)
			locks := storage.NewLockStore(kvfix.TableOf(fake.NewStorage(faults)))
			kvfix.RequireKind(t, tc.run(locks), tc.want)
		})
	}
}
