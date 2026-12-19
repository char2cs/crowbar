package storage_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakestorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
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
			locks := storage.NewLockStore(tableOf(fakestorage.NewStorage(fault.NewFaults())))
			requireNoError(t, locks.Set("locks/a", []byte("one"), 0))
			entry, found, err := locks.Get(tc.key)
			requireNoError(t, err)
			requireEqual(t, found, tc.wantFound)
			requireEqual(t, string(entry.Value), tc.wantValue)
			requireEqual(t, entry.Revision, tc.wantRev)
		})
	}
}

func lockConflictOf(err error) (
	revision uint64,
	conflicted bool,
) {
	var conflict lock.ConflictError
	conflicted = errors.As(err, &conflict)
	return conflict.Revision, conflicted
}

func TestLockStoreSetGuardsByRevision(t *testing.T) {
	cases := []struct {
		name         string
		seed         []string
		revision     uint64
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
			locks := storage.NewLockStore(tableOf(seeded(t, tc.seed...)))
			err := locks.Set("locks/a", []byte("two"), tc.revision)
			revision, conflicted := lockConflictOf(err)
			requireEqual(t, conflicted, tc.wantConflict)
			requireEqual(t, revision, tc.wantRevision)
			requireEqual(t, err == nil, !tc.wantConflict)
		})
	}
}

func TestLockStorePropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		call fault.CallName
		kind fault.ErrorKind
		want guest.ErrorKind
		run  func(storage.LockStore) error
	}{
		{"get unavailable", fault.CallStorageGet, fault.KindUnavailable, guest.KindUnavailable, func(l storage.LockStore) error {
			_, _, err := l.Get("locks/a")
			return err
		}},
		{"set full", fault.CallStorageSet, fault.KindFull, guest.KindFull, func(l storage.LockStore) error {
			return l.Set("locks/a", nil, 0)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fault.NewFaults()
			faults.Inject(tc.call, fault.NewError(tc.kind, "fault"), 1)
			locks := storage.NewLockStore(tableOf(fakestorage.NewStorage(faults)))
			requireKind(t, tc.run(locks), tc.want)
		})
	}
}
